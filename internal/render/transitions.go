package render

import (
 "fmt"
 "strings"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

// Apply video fades to the complete composition (including captions and frame).
// Apply audio fades before concatenation, on the clip's own timeline.
func fadeFilters(c timeline.Clip,audio bool) string {
 name:="fade"
 if audio{name="afade"}
 var filters []string
 if c.FadeInMS>0 {
  filters=append(filters,fmt.Sprintf("%s=t=in:st=0:d=%.3f",name,float64(c.FadeInMS)/1000))
 }
 if c.FadeOutMS>0 {
  filters=append(filters,fmt.Sprintf("%s=t=out:st=%.3f:d=%.3f",name,float64(c.DurationMS-c.FadeOutMS)/1000,float64(c.FadeOutMS)/1000))
 }
 if len(filters)==0{return ""}
 return ","+strings.Join(filters,",")
}
