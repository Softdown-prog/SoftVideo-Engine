package render

import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func cueAlpha(a timeline.TimedCaption)string{
 if a.FadeInMS==0&&a.FadeOutMS==0{return ""}
 in,out:="1","1"
 if a.FadeInMS>0{in=fmt.Sprintf("clip((t-%.3f)/%.3f,0,1)",float64(a.StartMS)/1000,float64(a.FadeInMS)/1000)}
 if a.FadeOutMS>0{out=fmt.Sprintf("clip((%.3f-t)/%.3f,0,1)",float64(a.EndMS)/1000,float64(a.FadeOutMS)/1000)}
 return ":alpha='"+in+"*"+out+"'"
}
