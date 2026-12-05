package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestColorFilterOrder(t *testing.T){
 p:=timeline.Project{Width:160,Height:120,FPS:30,Margin:8}
 c:=timeline.Clip{DurationMS:1000,Caption:"text",Brightness:20,Contrast:-10,Saturation:30,Gamma:25}
 want:="eq=brightness=0.20:contrast=0.90:saturation=1.30:gamma=1.25,"
 if got:=colorFilter(c);got!=want{t.Fatal(got)}
 for _,zoom:=range []int{0,130}{
  c.ZoomFrom=zoom
  f:=videoFilter(p,c,"caption.txt")
  if !strings.HasPrefix(f,want+"scale=")||strings.Index(f,"drawtext=")<strings.LastIndex(f,"pad="){t.Fatal(f)}
 }
 if colorFilter(timeline.Clip{})!=""{t.Fatal("neutral filter changed")}
}

func TestColorRenderPixels(t *testing.T){
 dir:=t.TempDir()
 src:=filepath.Join(dir,"source.mp4")
 // Two contrasting grey regions and a saturated red region.
 cmd:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=gray:s=160x80:r=30:d=1,drawbox=x=0:y=0:w=50:h=80:c=0x404040:t=fill,drawbox=x=50:y=0:w=50:h=80:c=0xc0c0c0:t=fill,drawbox=x=100:y=0:w=60:h=80:c=red:t=fill","-c:v","libx264","-threads","1",src)
 if b,err:=cmd.CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
 p:=timeline.Project{Version:1,Width:176,Height:96,FPS:30,Margin:8,Background:"204060",Clips:[]timeline.Clip{{MediaID:"test",DurationMS:1000}}}
 e:=Engine{Sources:source(src)}
 render:=func(name string,c timeline.Clip)[]byte{
  t.Helper()
  c.MediaID="test";c.DurationMS=1000;p.Clips[0]=c
  out:=filepath.Join(dir,name+".mp4")
  if err:=e.Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
  raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-frames:v","1","-pix_fmt","rgb24","-threads","1","-f","rawvideo","-").Output()
  if err!=nil||len(raw)!=176*96*3{t.Fatal("invalid frame",err,len(raw))}
  return raw
 }
 pixel:=func(raw []byte,x,y int)[]byte{i:=(y*176+x)*3;return raw[i:i+3]}
 lum:=func(raw []byte,x int)int{v:=pixel(raw,x,48);return (int(v[0])+int(v[1])+int(v[2]))/3}
 neutral:=render("neutral",timeline.Clip{})
 bright:=render("bright",timeline.Clip{Brightness:20})
 contrast:=render("contrast",timeline.Clip{Contrast:40})
 mono:=render("mono",timeline.Clip{Saturation:-100})
 gamma:=render("gamma",timeline.Clip{Gamma:60})
 if lum(bright,32)<=lum(neutral,32)+20{t.Fatal("brightness did not increase")}
 if lum(contrast,82)-lum(contrast,32)<=lum(neutral,82)-lum(neutral,32)+15{t.Fatal("contrast did not increase")}
 if lum(gamma,32)<=lum(neutral,32)+15{t.Fatal("gamma did not increase midtones")}
 red:=pixel(mono,138,48)
 if absColor(int(red[0])-int(red[1]))>8||absColor(int(red[1])-int(red[2]))>8{t.Fatal("saturation not removed",red)}
 border:=pixel(neutral,3,3)
 for _,raw:=range [][]byte{bright,contrast,mono,gamma}{
  other:=pixel(raw,3,3)
  for i:=range border{if absColor(int(border[i])-int(other[i]))>8{t.Fatal("frame color changed",border,other)}}
 }
}

func absColor(v int)int{if v<0{return -v};return v}
