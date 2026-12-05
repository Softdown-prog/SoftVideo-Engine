package timeline

import "fmt"

type CaptionInset int

const MaxCaptionInset = 1024

func validateCaptionInsets(p Project)error{
 if p.CaptionTopInset==0&&p.CaptionBottomInset==0{return nil}
 top,bottom:=int(p.CaptionTopInset),int(p.CaptionBottomInset)
 for _,v:=range []int{top,bottom}{
  if v<0||v>MaxCaptionInset||v>p.Height-8{return fmt.Errorf("invalid caption inset")}
 }
 if top==0{top=p.Height/20}
 if bottom==0{bottom=p.Height/20}
 if p.Height-top-bottom<8{return fmt.Errorf("caption insets leave insufficient canvas space")}
 return nil
}
