package timeline

import "fmt"

type TransitionKind string

const (
 TransitionFade TransitionKind = "fade"
 TransitionBlack TransitionKind = "fadeblack"
 TransitionWhite TransitionKind = "fadewhite"
 TransitionWipeLeft TransitionKind = "wipeleft"
 TransitionWipeRight TransitionKind = "wiperight"
 TransitionWipeUp TransitionKind = "wipeup"
 TransitionWipeDown TransitionKind = "wipedown"
 TransitionSlideLeft TransitionKind = "slideleft"
 TransitionSlideRight TransitionKind = "slideright"
 TransitionSlideUp TransitionKind = "slideup"
 TransitionSlideDown TransitionKind = "slidedown"
)

func TransitionKinds()[]string{
 return []string{"",string(TransitionFade),string(TransitionBlack),string(TransitionWhite),string(TransitionWipeLeft),string(TransitionWipeRight),string(TransitionWipeUp),string(TransitionWipeDown),string(TransitionSlideLeft),string(TransitionSlideRight),string(TransitionSlideUp),string(TransitionSlideDown)}
}

// XFadeName returns only a fixed, trusted FFmpeg filter option.
// Validation rejects unknown values before rendering.
func(k TransitionKind)XFadeName()(string,error){
 switch k{
 case "",TransitionFade:return "fade",nil
 case TransitionBlack,TransitionWhite,TransitionWipeLeft,TransitionWipeRight,TransitionWipeUp,TransitionWipeDown,TransitionSlideLeft,TransitionSlideRight,TransitionSlideUp,TransitionSlideDown:return string(k),nil
 default:return "",fmt.Errorf("unsupported transition kind")
 }
}
