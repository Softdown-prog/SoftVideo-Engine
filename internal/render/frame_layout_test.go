package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestFrameLayoutFilters(t *testing.T){
 p:=timeline.Project{Width:180,Height:320,FPS:30,MarginTop:40,MarginBottom:80,MarginLeft:12,MarginRight:20,BorderWidth:4,BorderColor:"ff0000",Background:"204060",AlignX:"right",AlignY:"top"}
 c:=timeline.Clip{DurationMS:1000,Caption:"test"}
 for _,zoom:=range []int{0,120}{
  c.ZoomFrom=zoom
  f:=videoFilter(p,c,"caption.txt")
  for _,want:=range []string{"scale=140:192","pad=140:192:ow-iw:0:0x204060","pad=148:200:4:4:0xff0000","pad=180:320:12:40:0x204060","drawtext="}{
   if !strings.Contains(f,want){t.Fatal(f,want)}
  }
  if strings.LastIndex(f,"pad=")>strings.Index(f,"drawtext="){t.Fatal("caption behind frame",f)}
 }
}

func TestFrameLayoutRender(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.mp4")
 if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=blue:s=160x90:r=30:d=1","-c:v","libx264","-threads","1",input).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
 p:=timeline.Project{Version:1,Width:180,Height:320,FPS:30,MarginTop:40,MarginBottom:80,MarginLeft:12,MarginRight:20,BorderWidth:4,BorderColor:"ff0000",Background:"204060",AlignY:"top",Clips:[]timeline.Clip{{MediaID:"test",DurationMS:1000}}}
 render:=func(name string)[]byte{
  t.Helper()
  out:=filepath.Join(dir,name+".mp4")
  if err:=(Engine{Sources:source(input)}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
  if err:=verifyFrames(context.Background(),out,30);err!=nil{t.Fatal(err)}
  raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-frames:v","1","-pix_fmt","rgb24","-threads","1","-f","rawvideo","-").Output()
  if err!=nil||len(raw)!=180*320*3{t.Fatal(len(raw),err)}
  return raw
 }
 pixel:=func(raw []byte,x,y int)[]byte{i:=(y*180+x)*3;return raw[i:i+3]}
 red:=func(v []byte)bool{return v[0]>180&&v[1]<60&&v[2]<60}
 blue:=func(v []byte)bool{return v[2]>180&&v[0]<60&&v[1]<60}
 bg:=func(v []byte)bool{return v[0]>15&&v[0]<50&&v[1]>40&&v[1]<90&&v[2]>70&&v[2]<125}
 top:=render("top")
 if !bg(pixel(top,90,20))||!red(pixel(top,90,42))||!blue(pixel(top,90,60))||!bg(pixel(top,90,200))||!red(pixel(top,90,238))||!bg(pixel(top,90,280)){t.Fatal("incorrect top layout")}
 p.AlignY="bottom"
 bottom:=render("bottom")
 if !bg(pixel(bottom,90,60))||!blue(pixel(bottom,90,200))||!red(pixel(bottom,90,42)){t.Fatal("incorrect bottom layout")}
 p.Clips[0].ZoomFrom=120;p.Clips[0].ZoomTo=140
 motion:=render("motion")
 if !red(pixel(motion,90,42))||!red(pixel(motion,90,238))||!bg(pixel(motion,90,280)){t.Fatal("motion moved frame")}
}
