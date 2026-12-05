package render

import (
 "fmt"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

// Zoom the fitted inner composition, not the outer frame or caption.
// One output frame per input frame, after the input has been normalized to FPS.
func motionFilter(p timeline.Project,c timeline.Clip,color string)string{
 w,h,_,_:=p.FrameArea()
 from,to:=c.ZoomRange()
 frames:=(c.DurationMS*int64(p.FPS)+999)/1000
 progress:=easeMotion(fmt.Sprintf("min(on/%d,1)",max(int64(1),frames-1)),c.MotionCurve)
 z:=fmt.Sprintf("%.2f+(%.2f)*%s",float64(from)/100,float64(to-from)/100,progress)
 x:=fmt.Sprintf("(iw-iw/zoom)*(0.5+(%.2f)*%s)",float64(c.PanX)/200,progress)
 y:=fmt.Sprintf("(ih-ih/zoom)*(0.5+(%.2f)*%s)",float64(c.PanY)/200,progress)
 if p.HasFrameLayout(){
  return fitScale(w,h,c)+detailFilters(c)+viewportPad(p,w,h,color)+fmt.Sprintf(",setsar=1,fps=%d,zoompan=z='%s':x='%s':y='%s':d=1:s=%dx%d:fps=%d",p.FPS,z,x,y,w,h,p.FPS)+outerFrame(p,color)+",setsar=1"
 }
 return fitScale(w,h,c)+detailFilters(c)+fmt.Sprintf(",pad=%d:%d:(ow-iw)/2:(oh-ih)/2:%s,setsar=1,fps=%d,zoompan=z='%s':x='%s':y='%s':d=1:s=%dx%d:fps=%d,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:%s,setsar=1",w,h,color,p.FPS,z,x,y,w,h,p.FPS,p.Width,p.Height,color)
}
