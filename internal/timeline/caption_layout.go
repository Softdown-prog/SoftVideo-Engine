package timeline

import (
 "fmt"
 "strings"
 "unicode/utf8"
)

type CaptionLayout string
func CaptionLayouts()[]string{return []string{"","legacy","safe"}}

func(p Project) SafeCaptions()bool{return p.CaptionLayout=="safe"}
func(p Project) CaptionFontSize(size int)int{
 if size==0{return max(1,min(p.Width,p.Height)/16)}
 return size
}

// Conservative bounds for the fixed DejaVu catalog, limited to printable
// Latin text. This intentionally rejects some strings that would fit.
func(p Project) CaptionSafeInsets()(x,top,bottom int){
 padding:=4
 if p.CaptionBoxMode=="custom"{padding=int(p.CaptionBoxPadding)}
 if p.CaptionBoxMode=="none"{padding=0}
 extra:=padding+int(p.CaptionStroke)+max(absCaption(int(p.CaptionShadowX)),absCaption(int(p.CaptionShadowY)))+2
 x=max(p.Width/20,extra)
 top=max(p.Height/20,extra,int(p.CaptionTopInset))
 bottom=max(p.Height/20,extra,int(p.CaptionBottomInset))
 return
}
func absCaption(n int)int{if n<0{return -n};return n}

// CaptionText wraps at word boundaries and rejects text whose conservative
// bounds cannot fit in its third of the canvas. No implicit truncation.
func(p Project) CaptionText(text,position string,size int)(string,error){
 if !p.SafeCaptions(){return text,nil}
 size=p.CaptionFontSize(size)
 x,top,bottom:=p.CaptionSafeInsets()
 capacity:=(p.Width-2*x)/(2*size)
 height:=p.Height/3
 switch position{case "top":height-=top+xSafeExtra(p);case "center":height-=2*xSafeExtra(p);default:height-=bottom+xSafeExtra(p)}
 if capacity<1||height<2*size{return "",fmt.Errorf("caption region too small")}
 var lines []string
 for _,line:=range strings.Split(text,"\n"){
  var current string
  for _,word:=range strings.Fields(line){
   for _,r:=range word{if r<32||r>0x024f{return "",fmt.Errorf("safe caption layout supports Latin text only")}}
   if utf8.RuneCountInString(word)>capacity{return "",fmt.Errorf("caption word exceeds safe region")}
   candidate:=word
   if current!=""{candidate=current+" "+word}
   if utf8.RuneCountInString(candidate)>capacity{lines=append(lines,current);current=word}else{current=candidate}
  }
  if current!=""{lines=append(lines,current)}
 }
 if len(lines)==0||len(lines)>3||len(lines)*2*size>height{return "",fmt.Errorf("caption exceeds safe region; use shorter text or smaller font")}
 return strings.Join(lines,"\n"),nil
}
func xSafeExtra(p Project)int{
 padding:=4
 if p.CaptionBoxMode=="custom"{padding=int(p.CaptionBoxPadding)}
 if p.CaptionBoxMode=="none"{padding=0}
 return padding+int(p.CaptionStroke)+max(absCaption(int(p.CaptionShadowX)),absCaption(int(p.CaptionShadowY)))+2
}
func validateCaptionLayout(p Project)error{
 if !oneOf(string(p.CaptionLayout),CaptionLayouts()){return fmt.Errorf("invalid caption layout")}
 if !p.SafeCaptions(){return nil}
 for _,c:=range p.Clips{
  if c.Caption!=""{if _,err:=p.CaptionText(c.Caption,c.CaptionPosition,c.CaptionSize);err!=nil{return err}}
  for _,a:=range c.Captions{if _,err:=p.CaptionText(a.Text,a.Position,a.Size);err!=nil{return err}}
 }
 return nil
}
