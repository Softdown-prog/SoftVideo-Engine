package render

import (
 "fmt"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func videoFilter(p timeline.Project,c timeline.Clip,captionFile string)string {
 w,h:=p.Width,p.Height
 color:="black"
 if p.Background!=""{color="0x"+p.Background}
 innerW,innerH:=w-2*p.Margin,h-2*p.Margin
 filter:=fitScale(innerW,innerH,c)+detailFilters(c)+fmt.Sprintf(",pad=%d:%d:(ow-iw)/2:(oh-ih)/2:%s,setsar=1,fps=%d",w,h,color,p.FPS)
 if p.HasFrameLayout(){
  vw,vh,_,_:=p.FrameArea()
  filter=fitScale(vw,vh,c)+detailFilters(c)+viewportPad(p,vw,vh,color)+outerFrame(p,color)+fmt.Sprintf(",setsar=1,fps=%d",p.FPS)
 }
 if c.HasMotion(){filter=motionFilter(p,c,color)}
 filter=speedVideo(c)+cropFilter(c)+colorFilter(c)+filter
 if c.Caption!=""{filter+=captionFilter(p,c.CaptionPosition,c.CaptionSize,captionFile)}
 return filter+timedCaptionFilters(p,c,captionFile)
}
