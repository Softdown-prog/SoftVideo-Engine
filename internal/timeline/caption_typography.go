package timeline

import "fmt"

type CaptionFont string
type CaptionColor string
type CaptionAlign string
type CaptionBoxMode string
type CaptionStroke int
type CaptionShadow int
type CaptionBoxOpacity int
type CaptionBoxPadding int

func CaptionFonts()[]string{return []string{"","sans","sans_bold","serif","serif_bold","mono","mono_bold"}}
func CaptionAlignments()[]string{return []string{"","left","center","right"}}
func CaptionBoxModes()[]string{return []string{"","default","custom","none"}}

func oneOf(value string,allowed []string)bool{
 for _,v:=range allowed{if value==v{return true}}
 return false
}

func validateCaptionTypography(p Project)error{
 if !oneOf(string(p.CaptionFont),CaptionFonts())||!oneOf(string(p.CaptionAlign),CaptionAlignments())||!oneOf(string(p.CaptionBoxMode),CaptionBoxModes()){return fmt.Errorf("invalid caption typography option")}
 for _,v:=range []CaptionColor{p.CaptionColor,p.CaptionStrokeColor,p.CaptionShadowColor,p.CaptionBoxColor}{
  if v!=""&&!colorHex.MatchString(string(v)){return fmt.Errorf("caption colors must be six hexadecimal digits")}
 }
 if p.CaptionStroke<0||p.CaptionStroke>8||(p.CaptionStroke==0&&p.CaptionStrokeColor!=""){return fmt.Errorf("invalid caption stroke")}
 if p.CaptionShadowX< -8||p.CaptionShadowX>8||p.CaptionShadowY< -8||p.CaptionShadowY>8||(p.CaptionShadowX==0&&p.CaptionShadowY==0&&p.CaptionShadowColor!=""){return fmt.Errorf("invalid caption shadow")}
 if p.CaptionBoxOpacity<0||p.CaptionBoxOpacity>100||p.CaptionBoxPadding<0||p.CaptionBoxPadding>32{return fmt.Errorf("invalid caption box")}
 if p.CaptionBoxMode!="custom"&&(p.CaptionBoxColor!=""||p.CaptionBoxOpacity!=0||p.CaptionBoxPadding!=0){return fmt.Errorf("caption box options require custom mode")}
 return nil
}
