package render

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
	"github.com/Softdown-prog/SoftVideo-Engine/internal/watermark"
)

func TestWatermarkRoundTrip(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	input := filepath.Join(dir, "input.mp4")
	run := func(args ...string) {
		t.Helper()
		if b, err := exec.Command("ffmpeg", append([]string{"-nostdin", "-v", "error", "-filter_threads", "1"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
	}
	run("-f", "lavfi", "-i", "testsrc2=s=640x360:r=30:d=4", "-c:v", "libx264", "-threads", "2", input)
	t.Setenv(watermark.KeyEnv, "round-trip-test")
	p := timeline.Project{Version: 1, Width: 640, Height: 360, FPS: 30, Clips: []timeline.Clip{{MediaID: "test", DurationMS: 4000}}}
	output := filepath.Join(dir, "marked.mp4")
	if err := (Engine{Sources: source(input)}).Render(ctx, p, output); err != nil {
		t.Fatal(err)
	}
	recompressed := filepath.Join(dir, "recompressed.mp4")
	run("-i", output, "-vf", "scale=320:180", "-c:v", "libx264", "-crf", "30", "-threads", "2", "-map_metadata", "-1", recompressed)
	for _, tc := range []struct {
		path, key string
		want      bool
	}{{output, "round-trip-test", true}, {recompressed, "round-trip-test", true}, {input, "round-trip-test", false}, {output, "wrong-key", false}} {
		r, err := watermark.Detect(ctx, tc.path, tc.key)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s key=%q: %+v", filepath.Base(tc.path), tc.key, r)
		if (r.Status == "detected") != tc.want {
			t.Fatalf("unexpected result: %+v", r)
		}
	}
}

func TestWatermarkDefaultPortrait(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	input := filepath.Join(dir, "input.mp4")
	if b, err := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "testsrc2=s=360x640:r=30:d=2", "-f", "lavfi", "-i", "sine=frequency=440:duration=2", "-c:v", "libx264", "-threads", "1", "-c:a", "aac", "-shortest", input).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	t.Setenv(watermark.KeyEnv, "")
	for _, profile := range []timeline.EncodingProfile{timeline.EncodingStandard, timeline.EncodingEconomy, timeline.EncodingHigh} {
		p := timeline.Project{Version: 1, Width: 360, Height: 640, FPS: 30, AudioMode: "original", EncodingProfile: profile, Clips: []timeline.Clip{{MediaID: "test", DurationMS: 2000}}}
		out := filepath.Join(dir, string(profile)+".mp4")
		if err := (Engine{Sources: source(input)}).Render(ctx, p, out); err != nil {
			t.Fatal(err)
		}
		r, err := watermark.Detect(ctx, out, "")
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %+v", profile, r)
		if r.Status != "detected" {
			t.Fatalf("public signature not detected: %+v", r)
		}
		if err := verifyFrames(ctx, out, 60); err != nil {
			t.Fatal(err)
		}
		ok, err := hasAudio(ctx, out)
		if err != nil || !ok {
			t.Fatalf("audio missing: %v", err)
		}
	}
}
