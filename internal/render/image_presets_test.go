package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestImagePresetRender(t *testing.T){
 dir:=t.TempDir()
 src:=filepath.Join(dir,"input.mp4")
 if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","testsrc2=s=160x90:r=30:d=1","-c:v","libx264","-threads","1",src).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
 for _,preset:=range timeline.ImagePresets(){
  t.Run(preset.ID,func(t *testing.T){
   c:=preset.Settings.Apply(timeline.Clip{MediaID:"test",DurationMS:1000,Caption:"TEST",CaptionSize:10})
   p:=timeline.Project{Version:1,Width:180,Height:320,FPS:30,Clips:[]timeline.Clip{c}}
   out:=filepath.Join(dir,preset.ID+".mp4")
   if err:=(Engine{Sources:source(src)}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
   if err:=verifyFrames(context.Background(),out,30);err!=nil{t.Fatal(err)}
  })
 }
}
