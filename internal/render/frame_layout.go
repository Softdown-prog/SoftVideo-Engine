package render

import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

// Position the fitted image inside its viewport, without cropping or stretching.
func viewportPad(p timeline.Project,w,h int,color string)string{
 x,y:="(ow-iw)/2","(oh-ih)/2"
 switch p.AlignX{case "left":x="0";case "right":x="ow-iw"}
 switch p.AlignY{case "top":y="0";case "bottom":y="oh-ih"}
 return fmt.Sprintf(",pad=%d:%d:%s:%s:%s",w,h,x,y,color)
}

// Add a fixed border around the viewport, then place it on the output canvas.
// The border is outside the video area and never covers source pixels.
func outerFrame(p timeline.Project,color string)string{
 w,h,x,y:=p.FrameArea()
 b:=int(p.BorderWidth)
 s:=""
 if b>0{
  border:="white";if p.BorderColor!=""{border="0x"+p.BorderColor}
  s=fmt.Sprintf(",pad=%d:%d:%d:%d:%s",w+2*b,h+2*b,b,b,border)
 }
 return s+fmt.Sprintf(",pad=%d:%d:%d:%d:%s",p.Width,p.Height,x-b,y-b,color)
}
