package render

import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func cropFilter(c timeline.Clip)string{
 if !c.HasCrop(){return ""}
 // Equal fractions of each source axis, rounded to even dimensions.
 // Offsets are constrained to the remaining source area.
 return fmt.Sprintf("crop=w='max(2,trunc(iw*%d/200)*2)':h='max(2,trunc(ih*%d/200)*2)':x='(iw-ow)*%.3f':y='(ih-oh)*%.3f',",c.CropPercent,c.CropPercent,float64(int(c.CropX)+100)/200,float64(int(c.CropY)+100)/200)
}
func easeMotion(progress string,curve timeline.MotionCurve)string{
 switch curve{
 case "ease_in":return "("+progress+"*"+progress+")"
 case "ease_out":return "(1-(1-"+progress+")*(1-"+progress+"))"
 case "ease_in_out":return "("+progress+"*"+progress+"*(3-2*"+progress+"))"
 default:return progress
 }
}
