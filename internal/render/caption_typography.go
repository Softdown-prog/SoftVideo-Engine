package render

import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

// The six files are installed by fonts-dejavu-core in the Linux image.
// No user-controlled font names or paths are passed to FFmpeg.
func captionFont(font timeline.CaptionFont)string{
 var file string
 switch font{
 case "sans":file="DejaVuSans.ttf"
 case "sans_bold":file="DejaVuSans-Bold.ttf"
 case "serif":file="DejaVuSerif.ttf"
 case "serif_bold":file="DejaVuSerif-Bold.ttf"
 case "mono":file="DejaVuSansMono.ttf"
 case "mono_bold":file="DejaVuSansMono-Bold.ttf"
 default:return "font=DejaVu Sans"
 }
 return "fontfile=/usr/share/fonts/truetype/dejavu/"+file
}

func captionColor(c timeline.CaptionColor,fallback string)string{
 if c==""{return fallback}
 return "0x"+string(c)
}

func captionDecorations(p timeline.Project)string{
 box:=":box=1:boxcolor=black@0.65:boxborderw=4"
 switch p.CaptionBoxMode{
 case "none":box=":box=0"
 case "custom":
  opacity:=int(p.CaptionBoxOpacity);if opacity==0{opacity=65}
  box=fmt.Sprintf(":box=1:boxcolor=%s@%.2f:boxborderw=%d",captionColor(p.CaptionBoxColor,"black"),float64(opacity)/100,p.CaptionBoxPadding)
 }
 if p.CaptionStroke>0{box+=fmt.Sprintf(":borderw=%d:bordercolor=%s",p.CaptionStroke,captionColor(p.CaptionStrokeColor,"black"))}
 if p.CaptionShadowX!=0||p.CaptionShadowY!=0{box+=fmt.Sprintf(":shadowx=%d:shadowy=%d:shadowcolor=%s",p.CaptionShadowX,p.CaptionShadowY,captionColor(p.CaptionShadowColor,"black"))}
 return box
}

func captionHorizontal(p timeline.Project)string{
 switch p.CaptionAlign{
 case "left":return "w*0.05"
 case "right":return "w-tw-w*0.05"
 default:return "(w-tw)/2"
 }
}
