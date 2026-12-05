package timeline

import "fmt"

type FrameMargin int
type FrameBorder int
type FrameAlignX string
type FrameAlignY string

const MaxFrameMargin = 1024
const MaxFrameBorder = 64

func FrameAlignXValues()[]string{return []string{"","left","center","right"}}
func FrameAlignYValues()[]string{return []string{"","top","center","bottom"}}

func(p Project) HasFrameLayout()bool{
 return p.MarginTop!=0||p.MarginRight!=0||p.MarginBottom!=0||p.MarginLeft!=0||p.BorderWidth!=0||p.BorderColor!=""||p.AlignX!=""||p.AlignY!=""
}

// FrameArea describes the fitted video viewport, excluding the border.
func(p Project) FrameArea()(w,h,x,y int){
 if !p.HasFrameLayout(){return p.Width-2*p.Margin,p.Height-2*p.Margin,p.Margin,p.Margin}
 b:=int(p.BorderWidth)
 return p.Width-int(p.MarginLeft)-int(p.MarginRight)-2*b,p.Height-int(p.MarginTop)-int(p.MarginBottom)-2*b,int(p.MarginLeft)+b,int(p.MarginTop)+b
}

func validateFrameLayout(p Project)error{
 if !p.HasFrameLayout(){return nil}
 if p.Margin!=0{return fmt.Errorf("legacy margin cannot be combined with advanced frame layout")}
 for _,m:=range []FrameMargin{p.MarginTop,p.MarginRight,p.MarginBottom,p.MarginLeft}{
  if m<0||m>MaxFrameMargin||m%2!=0{return fmt.Errorf("frame margins must be even and between 0 and 1024")}
 }
 if p.BorderWidth<0||p.BorderWidth>MaxFrameBorder||p.BorderWidth%2!=0{return fmt.Errorf("frame border must be even and between 0 and 64")}
 if p.BorderColor!=""&&(p.BorderWidth==0||!colorHex.MatchString(p.BorderColor)){return fmt.Errorf("border color requires positive width and six hexadecimal digits")}
 switch p.AlignX{case "","left","center","right":default:return fmt.Errorf("invalid horizontal alignment")}
 switch p.AlignY{case "","top","center","bottom":default:return fmt.Errorf("invalid vertical alignment")}
 w,h,_,_:=p.FrameArea()
 if w<2||h<2{return fmt.Errorf("frame layout leaves no video viewport")}
 return nil
}
