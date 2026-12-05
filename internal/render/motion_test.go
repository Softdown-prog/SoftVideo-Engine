package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestMotionFilter(t *testing.T){
 p:=timeline.Project{Width:160,Height:90,FPS:30,Margin:8}
 c:=timeline.Clip{DurationMS:1000,ZoomFrom:200,ZoomTo:150,PanX:100}
 f:=motionFilter(p,c,"black")
 for _,want:=range []string{"zoompan=","min(on/29,1)","2.00+(-0.50)","d=1:s=144x74:fps=30","pad=160:90"}{if !strings.Contains(f,want){t.Fatal(f)}}
}

func TestMotionRender(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"source.mp4")
 cmd:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=red:s=160x90:r=30:d=1,drawbox=x=80:y=0:w=80:h=90:color=blue:t=fill","-c:v","mpeg4",input)
 if b,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 p:=timeline.Project{Version:1,Width:160,Height:90,FPS:30,Margin:8,Background:"204060",Clips:[]timeline.Clip{{MediaID:"x",DurationMS:1000,ZoomFrom:200,PanX:100}}}
 out:=filepath.Join(dir,"out.mp4")
 if e:=(Engine{Sources:source(input)}).Render(context.Background(),p,out);e!=nil{t.Fatal(e)}
 if e:=verifyFrames(context.Background(),out,30);e!=nil{t.Fatal(e)}
 raw,e:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:v:0","-f","rawvideo","-pix_fmt","rgb24","-threads","1","-").Output()
 if e!=nil||len(raw)!=30*160*90*3{t.Fatal("unexpected frame data",e,len(raw))}
 pixel:=func(frame,x,y int)[]byte{idx:=((frame*90+y)*160+x)*3;return raw[idx:idx+3]}
 a,b:=pixel(0,20,45),pixel(29,20,45)
 if a[0]<150||a[2]>100||b[2]<150||b[0]>100{t.Fatalf("pan did not move from red to blue: %v %v",a,b)}
 for _,i:=range []int{0,29}{v:=pixel(i,0,0);if v[0]<15||v[0]>50||v[1]<45||v[1]>85||v[2]<75||v[2]>115{t.Fatalf("frame changed: %v",v)}}
}
