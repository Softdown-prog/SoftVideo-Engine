package watermark

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const sampleEdge = Grid * 2
const groups = Grid * Grid / 4

type Result struct {
	Signature string  `json:"signature"`
	Status    string  `json:"status"`
	Frames    int     `json:"sampled_frames"`
	Signal    float64 `json:"signal"`
	Score     float64 `json:"score"`
	Keyed     bool    `json:"keyed"`
}

// Detect samples up to 120 frames, one per second; a bounded local decode,
// not a signature of file integrity. A missing result is not proof of origin.
func Detect(ctx context.Context, path, key string) (Result, error) {
	r := Result{Signature: Version, Status: "inconclusive", Keyed: key != ""}
	path, err := filepath.Abs(path)
	if err != nil {
		return r, err
	}
	stat, err := os.Stat(path)
	if err != nil {
		return r, err
	}
	if !stat.Mode().IsRegular() {
		return r, fmt.Errorf("expected regular video file")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	args := []string{"-nostdin", "-v", "error", "-threads", "2", "-filter_threads", "1", "-protocol_whitelist", "file", "-format_whitelist", "mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,avi,mpegts", "-i", path, "-map", "0:v:0", "-an", "-sn", "-dn", "-vf", fmt.Sprintf("fps=1:start_time=0:round=up,scale=%d:%d:flags=area,format=gray", sampleEdge, sampleEdge), "-frames:v", "120", "-f", "rawvideo", "-pix_fmt", "gray", "-threads", "1", "pipe:1"}
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return r, err
	}
	if err = cmd.Start(); err != nil {
		return r, err
	}
	var accum [groups]float64
	frame := make([]byte, sampleEdge*sampleEdge)
	for {
		_, err = io.ReadFull(pipe, frame)
		if err == io.EOF {
			break
		}
		if err != nil {
			cancel()
			_ = cmd.Wait()
			return r, fmt.Errorf("decode frame: %w", err)
		}
		measure(frame, key, &accum)
		r.Frames++
	}
	if err = cmd.Wait(); err != nil {
		return r, fmt.Errorf("video decode: %w", err)
	}
	if r.Frames == 0 {
		return r, nil
	}
	var sum, sq float64
	for _, v := range accum {
		v /= float64(r.Frames)
		sum += v
		sq += v * v
	}
	r.Signal = sum / float64(groups)
	variance := math.Max(0, sq/float64(groups)-r.Signal*r.Signal)
	r.Score = r.Signal / math.Sqrt(math.Max(variance, 0.25)/float64(groups))
	if r.Signal >= 1.0 && r.Score >= 5.0 {
		r.Status = "detected"
	} else if r.Score < 2.5 {
		r.Status = "not_detected"
	}
	return r, nil
}

func measure(frame []byte, key string, accum *[groups]float64) {
	cell := func(x, y int) float64 {
		i := (y*2)*sampleEdge + x*2
		return float64(int(frame[i])+int(frame[i+1])+int(frame[i+sampleEdge])+int(frame[i+sampleEdge+1])) / 4
	}
	k := 0
	for y := 0; y < Grid; y += 2 {
		for x := 0; x < Grid; x += 2 {
			d := (cell(x, y) - cell(x+1, y) - cell(x, y+1) + cell(x+1, y+1)) / 4 * float64(sign(x, y, key))
			// Cap high-contrast scene edges so a handful of cells cannot dominate.
			accum[k] += math.Max(-16, math.Min(16, d))
			k++
		}
	}
}
