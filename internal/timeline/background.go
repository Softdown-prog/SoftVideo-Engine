package timeline

import "fmt"

type BackgroundMode string
type BackgroundBlur int

const (
 BackgroundSolid BackgroundMode = "solid"
 BackgroundGradient BackgroundMode = "gradient"
 BackgroundVideoBlur BackgroundMode = "blur"
 MaxBackgroundBlur = 20
)

func BackgroundModes()[]string{return []string{"","solid","gradient","blur"}}

func(p Project) HasDynamicBackground()bool{
 return p.BackgroundMode==BackgroundGradient||p.BackgroundMode==BackgroundVideoBlur
}

func validateBackground(p Project)error{
 switch p.BackgroundMode{
 case "",BackgroundSolid:
  if p.BackgroundEnd!=""||p.BackgroundBlur!=0{return fmt.Errorf("background options require gradient or blur mode")}
  return nil
 case BackgroundGradient:
  if !colorHex.MatchString(p.Background)||!colorHex.MatchString(p.BackgroundEnd)||p.BackgroundBlur!=0{return fmt.Errorf("gradient requires two hexadecimal colors and no blur strength")}
 case BackgroundVideoBlur:
  if p.BackgroundEnd!=""||p.BackgroundBlur<0||p.BackgroundBlur>MaxBackgroundBlur{return fmt.Errorf("invalid blur background options")}
 default:return fmt.Errorf("invalid background mode")
 }
 w,h,_,_:=p.FrameArea()
 b:=int(p.BorderWidth)
 if w+2*b==p.Width&&h+2*b==p.Height{return fmt.Errorf("dynamic background requires an exterior margin")}
 if int64(p.Width)*int64(p.Height)>2073600||p.FPS>30{return fmt.Errorf("dynamic backgrounds require at most 2073600 pixels and 30 fps")}
 if p.BackgroundMode==BackgroundVideoBlur{
  var total int64
  for _,c:=range p.Clips{total+=c.DurationMS}
  if total>120000{return fmt.Errorf("blur background supports at most 120 seconds")}
 }
 return nil
}
