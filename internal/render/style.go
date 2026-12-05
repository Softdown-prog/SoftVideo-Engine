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
 filter:=fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease:force_divisible_by=2,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:%s,setsar=1,fps=%d",innerW,innerH,w,h,color,p.FPS)
 if c.HasMotion(){filter=motionFilter(p,c,color)}
 filter=colorFilter(c)+filter
 if c.Caption!=""{filter+=captionFilter(p,c.CaptionPosition,c.CaptionSize,captionFile)}
 return filter+timedCaptionFilters(p,c,captionFile)
}
