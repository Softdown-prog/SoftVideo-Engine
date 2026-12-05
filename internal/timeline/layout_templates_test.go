package timeline

import (
 "encoding/json"
 "reflect"
 "testing"
)

func TestLayoutTemplates(t *testing.T){
 catalog:=LayoutTemplates()
 if len(catalog)!=3{t.Fatal(len(catalog))}
 seen:=map[string]bool{}
 base:=Project{Version:1,Margin:20,BackgroundBlur:12,BackgroundEnd:"ffffff",AlignX:"left",AlignY:"bottom",AudioMode:"original",Clips:[]Clip{{MediaID:"test",DurationMS:1000}}}
 for _,preset:=range catalog{
  if preset.ID==""||seen[preset.ID]{t.Fatal(preset.ID)};seen[preset.ID]=true
  p:=preset.Settings.Apply(base)
  if err:=Validate(p);err!=nil{t.Fatal(preset.ID,err)}
  if !reflect.DeepEqual(p.Clips,base.Clips)||p.AudioMode!=base.AudioMode{t.Fatal("unrelated settings changed")}
  raw,err:=json.Marshal(preset.Settings);if err!=nil{t.Fatal(err)}
  decoded:=base
  if err=json.Unmarshal(raw,&decoded);err!=nil||!reflect.DeepEqual(decoded,p){t.Fatal("fragment differs from Apply",err)}
  a:=preset.SafeArea
  w,h,x,y:=p.FrameArea()
  b:=int(p.BorderWidth)
  if a.X<0||a.Y<0||a.Width<=0||a.Height<=0||a.X+a.Width>p.Width||a.Y+a.Height>p.Height||x-b<a.X||y-b<a.Y||x+w+b>a.X+a.Width||y+h+b>a.Y+a.Height{t.Fatal("viewport outside safe area",preset.ID)}
  if preset.Title.Position!="top"||preset.CTA.Position!="bottom"||preset.Title.ExampleText==""||preset.CTA.ExampleText==""{t.Fatal("invalid hints")}
  if int(p.CaptionTopInset)-4<a.Y||int(p.CaptionTopInset)+preset.Title.Size+4>y-b||p.Height-int(p.CaptionBottomInset)+4>a.Y+a.Height||p.Height-int(p.CaptionBottomInset)-preset.CTA.Size-4<y+h+b{t.Fatal("caption hint outside reserved region",preset.ID)}
  exists:=false
  for _,image:=range ImagePresets(){if image.ID==preset.ImagePresetID{exists=true}}
  if !exists{t.Fatal("unknown image preset",preset.ImagePresetID)}
 }
 catalog[0].Settings.Width=2
 if LayoutTemplates()[0].Settings.Width!=720{t.Fatal("catalog mutated")}
}

func TestCaptionInsets(t *testing.T){
 p:=Project{Version:1,Width:180,Height:320,FPS:30,CaptionTopInset:30,CaptionBottomInset:70,Clips:[]Clip{{MediaID:"test",DurationMS:1000}}}
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 for _,pair:=range [][2]CaptionInset{{-1,0},{0,-1},{1025,0},{0,313},{160,160},{310,0}}{
  q:=p;q.CaptionTopInset,q.CaptionBottomInset=pair[0],pair[1]
  if Validate(q)==nil{t.Fatal("accepted invalid insets",pair)}
 }
 p.CaptionTopInset,p.CaptionBottomInset=0,0
 if err:=Validate(p);err!=nil{t.Fatal("legacy regression",err)}
}
