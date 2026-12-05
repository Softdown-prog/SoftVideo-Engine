package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestBackgroundGraph(t *testing.T){
 p:=timeline.Project{Width:180,Height:320,FPS:30,BackgroundMode:timeline.BackgroundGradient,Background:"ff0000",BackgroundEnd:"0000ff",MarginTop:40,MarginBottom:80,BorderWidth:4}
 c:=timeline.Clip{DurationMS:1000,Caption:"title",FadeInMS:100,ZoomFrom:120}
 graph:=backgroundGraph(p,c,"caption.txt")
 for _,want:=range []string{"split=2","scale=2:128","geq=","zoompan=","overlay=x=0:y=40:shortest=1","drawtext=","fade=t=in","[video]"}{
  if !strings.Contains(graph,want){t.Fatal(want,graph)}
 }
 if strings.Index(graph,"drawtext=")<strings.Index(graph,"overlay="){t.Fatal("caption before composition")}
 args:=strings.Join(clipArgs(p,c,"in.mp4","out.mp4","caption.txt",false)," ")
 if !strings.Contains(args,"-filter_complex ")||!strings.Contains(args,"-map [video]")||strings.Contains(args," -vf "){t.Fatal(args)}
 p.BackgroundMode="";p.BackgroundEnd=""
 args=strings.Join(clipArgs(p,c,"in.mp4","out.mp4","caption.txt",false)," ")
 if !strings.Contains(args," -vf ")||strings.Contains(args,"-filter_complex "){t.Fatal("legacy graph changed")}
}

func TestBackgroundRender(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.mp4")
 if data,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=blue:s=160x90:r=30:d=1,drawbox=x=0:y=0:w=80:h=90:c=red:t=fill","-c:v","libx264","-threads","1",input).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,data)}
 p:=timeline.Project{Version:1,Width:180,Height:320,FPS:30,AudioMode:"original",MarginTop:60,MarginBottom:80,MarginLeft:12,MarginRight:20,BorderWidth:4,BorderColor:"00ff00",Background:"ff0000",BackgroundEnd:"0000ff",BackgroundMode:timeline.BackgroundGradient,AlignY:"top",Clips:[]timeline.Clip{{MediaID:"test",DurationMS:1000}}}
 render:=func(name string)[]byte{
  t.Helper()
  out:=filepath.Join(dir,name+".mp4")
  if err:=(Engine{Sources:source(input)}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
  if err:=verifyFrames(context.Background(),out,30);err!=nil{t.Fatal(err)}
  if ok,err:=hasAudio(context.Background(),out);err!=nil||!ok{t.Fatal("audio mapping changed",err)}
  raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-frames:v","1","-pix_fmt","rgb24","-threads","1","-f","rawvideo","-").Output()
  if err!=nil||len(raw)!=180*320*3{t.Fatal(len(raw),err)}
  return raw
 }
 pixel:=func(raw []byte,x,y int)[]byte{i:=(y*180+x)*3;return raw[i:i+3]}
 green:=func(v []byte)bool{return v[1]>180&&v[0]<60&&v[2]<60}
 gradient:=render("gradient")
 top,bottom:=pixel(gradient,90,8),pixel(gradient,90,310)
 if top[0]<210||top[2]>50||bottom[2]<210||bottom[0]>50{t.Fatal("gradient missing",top,bottom)}
 if !green(pixel(gradient,90,62)){t.Fatal("border missing")}
 p.BackgroundMode=timeline.BackgroundVideoBlur;p.BackgroundEnd="";p.Background="";p.BackgroundBlur=12
 blur:=render("blur")
 left,right:=pixel(blur,20,20),pixel(blur,160,20)
 if left[0]<150||right[2]<150{t.Fatal("background not from video",left,right)}
 l,r:=pixel(blur,40,100),pixel(blur,130,100)
 if l[0]<200||r[2]<200||!green(pixel(blur,90,62)){t.Fatal("foreground or border degraded",l,r)}
 p.Clips[0].ZoomFrom=120;p.Clips[0].Caption="TITLE";p.Clips[0].CaptionPosition="top";p.Clips[0].CaptionSize=16
 motion:=render("motion")
 if !green(pixel(motion,90,62)){t.Fatal("zoom moved border")}
}
