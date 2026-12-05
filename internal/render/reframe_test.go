package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestCropAndEasing(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.mp4")
 if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=red:s=160x96:r=30:d=1,drawbox=x=80:y=0:w=80:h=96:color=blue:t=fill","-c:v","libx264","-threads","1",input).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
 p:=timeline.Project{Version:1,Width:160,Height:96,FPS:30,Margin:8,Background:"203040",Clips:[]timeline.Clip{{MediaID:"test",DurationMS:1000,CropPercent:50,CropX:100}}}
 c:=p.Clips[0]
 f:=videoFilter(p,c,"caption.txt")
 if !strings.HasPrefix(f,"crop=")||strings.Index(f,"crop=")>strings.Index(f,"scale="){t.Fatal(f)}
 render:=func(name string)[]byte{
  t.Helper()
  out:=filepath.Join(dir,name+".mp4")
  if err:=(Engine{Sources:source(input)}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
  if err:=verifyFrames(context.Background(),out,30);err!=nil{t.Fatal(err)}
  raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-pix_fmt","rgb24","-threads","1","-f","rawvideo","-").Output()
  if err!=nil||len(raw)!=30*160*96*3{t.Fatal(len(raw),err)}
  return raw
 }
 pixel:=func(raw []byte,frame,x,y int)[]byte{i:=((frame*96+y)*160+x)*3;return raw[i:i+3]}
 crop:=render("crop")
 for _,x:=range []int{30,80,130}{v:=pixel(crop,15,x,48);if v[2]<170||v[0]>70{t.Fatal("crop incorrect",v)}}
 p.Clips[0].CropX=-100
 v:=pixel(render("left"),15,80,48);if v[0]<170||v[2]>70{t.Fatal("left crop incorrect",v)}
 p.Clips[0].CropPercent=0;p.Clips[0].CropX=0;p.Clips[0].ZoomFrom=200;p.Clips[0].PanX=100
 p.Clips[0].MotionCurve="linear"
 linear:=render("linear")
 for _,curve:=range []timeline.MotionCurve{"ease_in","ease_out","ease_in_out"}{
  p.Clips[0].MotionCurve=curve
  raw:=render(string(curve))
  n:=0
  for i:=5*160*96*3;i<12*160*96*3;i++{if raw[i]!=linear[i]{n++}}
  if n<100{t.Fatal("easing unchanged",curve,n)}
  for _,frame:=range []int{0,29}{a,b:=pixel(raw,frame,0,0),pixel(linear,frame,0,0);for i:=range a{d:=int(a[i])-int(b[i]);if d< -8||d>8{t.Fatal("frame moved",a,b)}}}
 }
}
