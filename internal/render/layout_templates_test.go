package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestLayoutTemplateRender(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.mp4")
 if b,e:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=blue:s=160x90:r=30:d=1","-c:v","libx264","-threads","1",input).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 for _,preset:=range timeline.LayoutTemplates(){
  t.Run(preset.ID,func(t *testing.T){
   p:=preset.Settings.Apply(timeline.Project{Version:1,Clips:[]timeline.Clip{{MediaID:"test",DurationMS:400}}})
   c:=&p.Clips[0]
   for _,image:=range timeline.ImagePresets(){if image.ID==preset.ImagePresetID{*c=image.Settings.Apply(*c)}}
   for _,hint:=range []timeline.CaptionHint{preset.Title,preset.CTA}{
    c.Captions=append(c.Captions,timeline.TimedCaption{Text:hint.ExampleText,Position:hint.Position,Size:hint.Size,EndMS:400})
   }
   out:=filepath.Join(dir,preset.ID+".mp4")
   if err:=(Engine{Sources:source(input)}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
   if err:=verifyFrames(context.Background(),out,12);err!=nil{t.Fatal(err)}
   raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-frames:v","1","-pix_fmt","gray","-threads","1","-f","rawvideo","-").Output()
   if err!=nil||len(raw)!=p.Width*p.Height{t.Fatal("invalid frame",len(raw),err)}
   _,h,_,y:=p.FrameArea()
   b:=int(p.BorderWidth)
   a:=preset.SafeArea
   top,bottom,outside:=0,0,0
   for i,v:=range raw{
    if v<220{continue}
    px,py:=i%p.Width,i/p.Width
    if px<a.X||px>=a.X+a.Width||py<a.Y||py>=a.Y+a.Height{outside++;continue}
    if py<y-b{top++}
    if py>=y+h+b{bottom++}
   }
   if top<50||bottom<50||outside>0{t.Fatal("template text outside reserved areas or missing",top,bottom,outside)}
  })
 }
}

func TestCustomCaptionInsets(t *testing.T){
 p:=timeline.Project{Width:720,Height:1280,CaptionTopInset:170,CaptionBottomInset:304}
 if !strings.Contains(captionFilter(p,"top",32,"caption.txt"),":y=170"){t.Fatal("top inset ignored")}
 if !strings.Contains(captionFilter(p,"bottom",24,"caption.txt"),":y='max(0,h-th-304)'"){t.Fatal("bottom inset ignored")}
}
