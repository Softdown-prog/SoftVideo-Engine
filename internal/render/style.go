package render

import (
 "fmt"
 "path/filepath"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func videoFilter(p timeline.Project,c timeline.Clip,captionFile string)string {
 w,h:=p.Width,p.Height
 color:="black"
 if p.Background!=""{color="0x"+p.Background}
 innerW,innerH:=w-2*p.Margin,h-2*p.Margin
 filter:=fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease:force_divisible_by=2,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:%s,setsar=1,fps=%d",innerW,innerH,w,h,color,p.FPS)
 if c.HasMotion(){filter=motionFilter(p,c,color)}
 if c.Caption==""{return filter}
 size:=c.CaptionSize
 if size==0{size=max(1,min(w,h)/16)}
 y:="max(0,h-th-h*0.05)"
 if c.CaptionPosition=="top"{y="h*0.05"}
 // The file name is generated locally. The user text is read as literal data.
 return filter+fmt.Sprintf(",drawtext=font=DejaVu Sans:textfile=%s:expansion=none:fontcolor=white:fontsize=%d:box=1:boxcolor=black@0.65:boxborderw=4:x=(w-tw)/2:y=%s",filepath.Base(captionFile),size,y)
}
