package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestTimedCaptionFilter(t *testing.T){
 p:=timeline.Project{Width:180,Height:320}
 c:=timeline.Clip{Captions:[]timeline.TimedCaption{{Text:"%{evil}: 'text'",StartMS:500,EndMS:1000,Position:"top",Size:16}}}
 f:=timedCaptionFilters(p,c,"caption-000000.txt")
 if strings.Contains(f,c.Captions[0].Text)||!strings.Contains(f,"expansion=none")||!strings.Contains(f,"textfile=caption-000000-cue-00.txt")||!strings.Contains(f,"enable='gte(t,0.500)*lt(t,1.000)'"){t.Fatal(f)}
}

func TestTimedCaptionRender(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.mp4")
 if b,e:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=black:s=160x90:r=30:d=3","-c:v","mpeg4",input).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 p:=timeline.Project{Version:1,Width:180,Height:320,FPS:30,Clips:[]timeline.Clip{{MediaID:"x",StartMS:500,DurationMS:2000,Captions:[]timeline.TimedCaption{{Text:"TERRANIA",StartMS:400,EndMS:1000,Position:"top",Size:20},{Text:"100% ação",StartMS:1000,EndMS:1600,Position:"bottom",Size:20}}}}}
 out:=filepath.Join(dir,"out.mp4")
 if err:=(Engine{Sources:source(input)}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
 if err:=verifyFrames(context.Background(),out,60);err!=nil{t.Fatal(err)}
 raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:v:0","-vf","format=gray","-f","rawvideo","-threads","1","-").Output()
 if err!=nil||len(raw)!=60*180*320{t.Fatalf("unexpected frames %d %v",len(raw),err)}
 bright:=func(frame,lo,hi int)int{n:=0;for _,v:=range raw[(frame*320+lo)*180:(frame*320+hi)*180]{if v>180{n++}};return n}
 for _,tc:=range []struct{frame int;top,bottom bool}{{3,false,false},{12,true,false},{18,true,false},{30,false,true},{39,false,true},{54,false,false}}{
  if (bright(tc.frame,0,160)>40)!=tc.top||(bright(tc.frame,160,320)>40)!=tc.bottom{t.Fatalf("incorrect caption at frame %d: top=%d bottom=%d",tc.frame,bright(tc.frame,0,160),bright(tc.frame,160,320))}
 }
}

func TestBottomCaptionExpression(t *testing.T){
 p:=timeline.Project{Width:180,Height:320}
 f:=captionFilter(p,"bottom",16,"caption-000000.txt")
 if !strings.Contains(f,"y='max(0,h-th-h*0.05)'"){t.Fatalf("bottom expression must protect filter separator: %s",f)}
}
