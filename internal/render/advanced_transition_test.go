package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestAdvancedTransitionPatterns(t *testing.T){
 dir:=t.TempDir()
 sources:=audioSources{}
 for _,name:=range []string{"testsrc2","smptebars"}{
  path:=filepath.Join(dir,name+".mp4")
  if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i",name+"=s=160x96:r=30:d=1","-c:v","libx264","-threads","1",path).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
  sources[name]=path
 }
 p:=timeline.Project{Version:1,Width:160,Height:96,FPS:30,Clips:[]timeline.Clip{{MediaID:"testsrc2",DurationMS:1000},{MediaID:"smptebars",DurationMS:1000,CrossfadeMS:400}}}
 render:=func(kind timeline.TransitionKind)[]byte{
  t.Helper()
  p.Clips[1].TransitionKind=kind
  out:=filepath.Join(dir,string(kind)+".mp4")
  if err:=(Engine{Sources:sources}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
  if err:=verifyFrames(context.Background(),out,48);err!=nil{t.Fatal(err)}
  raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:v:0","-vf","select=eq(n\\,24)","-frames:v","1","-pix_fmt","rgb24","-threads","1","-f","rawvideo","-").Output()
  if err!=nil||len(raw)!=160*96*3{t.Fatal("invalid midpoint",err,len(raw))}
  return raw
 }
 baseline:=render(timeline.TransitionFade)
 for _,kind:=range []timeline.TransitionKind{timeline.TransitionRadial,timeline.TransitionCircleOpen,timeline.TransitionCircleClose,timeline.TransitionZoomIn,timeline.TransitionHBlur}{
  t.Run(string(kind),func(t *testing.T){
   actual:=render(kind)
   var sum int
   for i,v:=range actual{d:=int(v)-int(baseline[i]);if d<0{d=-d};sum+=d}
   if float64(sum)/float64(len(actual))<8{t.Fatal("effect indistinguishable from simple fade")}
  })
 }
}
