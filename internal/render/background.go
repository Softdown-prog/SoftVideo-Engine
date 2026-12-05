package render

import (
 "fmt"
 "strconv"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

// Render the gradient at 2x128, or blur at 160x160, before upscaling.
// The source is intentionally stretched only in the decorative background.
func backgroundCanvas(p timeline.Project)string{
 var filter string
 if p.BackgroundMode==timeline.BackgroundGradient{
  a,_:=strconv.ParseUint(p.Background,16,24)
  b,_:=strconv.ParseUint(p.BackgroundEnd,16,24)
  channel:=func(shift uint)string{
   start,end:=int(a>>shift&255),int(b>>shift&255)
   return fmt.Sprintf("'%d+(%d)*Y/(H-1)'",start,end-start)
  }
  filter=fmt.Sprintf("scale=2:128,format=gbrp,geq=r=%s:g=%s:b=%s",channel(16),channel(8),channel(0))
 }else{
  sigma:=int(p.BackgroundBlur);if sigma==0{sigma=12}
  filter=fmt.Sprintf("scale=160:160:flags=bilinear,gblur=sigma=%d:steps=2",sigma)
 }
 return filter+fmt.Sprintf(",scale=%d:%d:flags=bilinear,format=yuv420p,setsar=1",p.Width,p.Height)
}

// Compose the full canvas using separate background and foreground branches.
// All filter expressions are generated from validated numeric/enum fields.
func backgroundGraph(p timeline.Project,c timeline.Clip,captionFile string)string{
 w,h,x,y:=p.FrameArea()
 b:=int(p.BorderWidth)
 color:="black";if p.Background!=""{color="0x"+p.Background}
 foreground:=fitScale(w,h,c)+detailFilters(c)+viewportPad(p,w,h,color)+",setsar=1"
 if c.HasMotion(){
  viewport:=timeline.Project{Width:w,Height:h,FPS:p.FPS,AlignX:p.AlignX,AlignY:p.AlignY}
  foreground=motionFilter(viewport,c,color)
 }
 if b>0{
  border:="white";if p.BorderColor!=""{border="0x"+p.BorderColor}
  foreground+=fmt.Sprintf(",pad=%d:%d:%d:%d:%s",w+2*b,h+2*b,b,b,border)
 }
 graph:=fmt.Sprintf("[0:v:0]%sfps=%d,split=2[fg][bg];[bg]%s[canvas];[fg]%s[front];[canvas][front]overlay=x=%d:y=%d:shortest=1,setsar=1",speedVideo(c)+colorFilter(c),p.FPS,backgroundCanvas(p),cropFilter(c)+foreground,x-b,y-b)
 if c.Caption!=""{graph+=captionFilter(p,c.CaptionPosition,c.CaptionSize,captionFile)}
 return graph+timedCaptionFilters(p,c,captionFile)+fadeFilters(c,false)+"[video]"
}
