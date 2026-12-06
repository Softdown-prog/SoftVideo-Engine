package timeline

import (
 "fmt"
 "strings"
 "unicode"
 "unicode/utf8"
)

// TimedCaption uses clip-local time, independent of source trim or project offsets.
type TimedCaption struct {
 Text string `json:"text"`
 StartMS int64 `json:"start_ms"`
 EndMS int64 `json:"end_ms"`
 Position string `json:"position,omitempty"`
 Size int `json:"size,omitempty"`
 Color CaptionColor `json:"color,omitempty"`
 FadeInMS CaptionFade `json:"fade_in_ms,omitempty"`
 FadeOutMS CaptionFade `json:"fade_out_ms,omitempty"`
}

func (c TimedCaption) Anchor() string {
 if c.Position=="top"||c.Position=="center"{return c.Position}
 return "bottom"
}

func validateCaptions(p Project)error{
 total:=0
 for i,c:=range p.Clips{
  total+=len(c.Captions)
  if len(c.Captions)>16||total>256{return fmt.Errorf("too many timed captions")}
  if c.Caption!=""&&len(c.Captions)>0{return fmt.Errorf("clip %d cannot combine legacy and timed captions",i)}
  for j,a:=range c.Captions{
   if strings.TrimSpace(a.Text)==""||!utf8.ValidString(a.Text)||utf8.RuneCountInString(a.Text)>200{return fmt.Errorf("invalid timed caption text at clip %d caption %d",i,j)}
   for _,r:=range a.Text{if unicode.IsControl(r)&&r!='\n'{return fmt.Errorf("invalid timed caption character")}}
   if strings.Count(a.Text,"\n")>2{return fmt.Errorf("timed captions allow up to three lines")}
   if a.StartMS<0||a.EndMS<=a.StartMS||a.EndMS>c.DurationMS{return fmt.Errorf("invalid timed caption interval at clip %d caption %d",i,j)}
   if a.Position!=""&&a.Position!="top"&&a.Position!="bottom"&&!(p.SafeCaptions()&&a.Position=="center"){return fmt.Errorf("invalid timed caption position")}
   if a.Size!=0&&(a.Size<8||a.Size>128||a.Size>p.Height/3){return fmt.Errorf("invalid timed caption size")}
   if err:=validateCaptionAnimation(p,a);err!=nil{return err}
   for _,b:=range c.Captions[:j]{if a.Anchor()==b.Anchor()&&a.StartMS<b.EndMS&&b.StartMS<a.EndMS{return fmt.Errorf("overlapping timed captions at clip %d",i)}}
  }
 }
 return nil
}

// Clone copies all mutable nested timeline data for queue ownership.
func (p Project) Clone()Project{
 p.SoundEffects=append([]SoundEffect(nil),p.SoundEffects...)
 p.Clips=append([]Clip(nil),p.Clips...)
 for i:=range p.Clips{p.Clips[i].Captions=append([]TimedCaption(nil),p.Clips[i].Captions...)}
 return p
}
