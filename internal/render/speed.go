package render

import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

// Retiming precedes all FPS, motion, captions and fade filters.
func speedVideo(c timeline.Clip)string{
 if !c.HasSpeed(){return ""}
 return fmt.Sprintf("trim=duration=%s,settb=AVTB,setpts=(PTS-STARTPTS)*100/%d,",seconds(c.SourceDurationMS()),c.SpeedPercent())
}
func speedAudio(c timeline.Clip)string{
 if !c.HasSpeed(){return ""}
 return fmt.Sprintf("atrim=duration=%s,asetpts=PTS-STARTPTS,atempo=%.2f,",seconds(c.SourceDurationMS()),float64(c.SpeedPercent())/100)
}
