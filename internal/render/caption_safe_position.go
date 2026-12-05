package render

import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func safeCaptionPosition(p timeline.Project,position string)(x,y string){
 inset,top,bottom:=p.CaptionSafeInsets()
 x="(w-tw)/2"
 switch p.CaptionAlign{case "left":x=fmt.Sprint(inset);case "right":x=fmt.Sprintf("w-tw-%d",inset)}
 switch position{case "top":y=fmt.Sprint(top);case "center":y="(h-th)/2";default:y=fmt.Sprintf("h-th-%d",bottom)}
 return
}
