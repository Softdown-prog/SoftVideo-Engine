package render

import "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"

// encoderArgs is shared by clip encoding and the final transition encoder.
// Keep the legacy defaults for omitted profiles and cap encoder threads.
func encoderArgs(p timeline.Project) []string {
 preset,crf:="veryfast","23"
 switch p.EncodingProfile {
 case timeline.EncodingEconomy:
  crf="28"
 case timeline.EncodingHigh:
  preset,crf="fast","18"
 }
 return []string{"-c:v","libx264","-threads","2","-preset",preset,"-crf",crf,"-pix_fmt","yuv420p"}
}
