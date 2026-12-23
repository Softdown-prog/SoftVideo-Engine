package render

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
	"github.com/Softdown-prog/SoftVideo-Engine/internal/watermark"
)

// Finalize all exported videos after audio and visible overlays. Preserve audio
// and timestamps; never publish a partially encoded file.
func renderWatermark(ctx context.Context, p timeline.Project, source, output string) error {
	args := []string{"-nostdin", "-v", "error", "-threads", "2", "-protocol_whitelist", "file", "-format_whitelist", "mov,mp4,m4a,3gp,3g2,mj2", "-i", source}
	if p.Width >= watermark.MinDimension && p.Height >= watermark.MinDimension {
		mask := filepath.Join(filepath.Dir(output), "watermark.png")
		if err := watermark.WriteMask(mask, p.Width, p.Height, os.Getenv(watermark.KeyEnv)); err != nil {
			return err
		}
		args = append(args, "-threads", "1", "-protocol_whitelist", "file", "-f", "image2", "-pattern_type", "none", "-c:v", "png", "-i", mask, "-filter_complex_threads", "2", "-filter_complex", "[1:v:0]format=yuv420p[mask];[0:v:0][mask]blend=c0_expr='A+(B-128)/32*min(1,min(max(0,(A-16)/24),max(0,(235-A)/24)))':c1_expr=A:c2_expr=A:eof_action=repeat:repeatlast=1:shortest=0[video]", "-map", "[video]")
		args = append(args, encoderArgs(p)...)
	} else {
		// Tiny synthetic outputs cannot carry enough independent spatial cells.
		args = append(args, "-map", "0:v:0", "-c:v", "copy")
	}
	args = append(args, "-map", "0:a:0?", "-sn", "-dn", "-c:a", "copy", "-metadata", "comment=SoftVideo Engine / "+watermark.Version, "-movflags", "+faststart", output)
	if err := exec.CommandContext(ctx, "ffmpeg", args...).Run(); err != nil {
		return fmt.Errorf("watermark: %w", err)
	}
	if p.HasCrossfade() {
		var total int64
		for _, c := range p.Clips {
			total += c.DurationMS - c.CrossfadeMS
		}
		return verifyFrames(ctx, output, total*int64(p.FPS)/1000)
	}
	return nil
}
