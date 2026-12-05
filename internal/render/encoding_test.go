package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "reflect"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestEncoderProfiles(t *testing.T){
 for _,tc:=range []struct{profile timeline.EncodingProfile;preset,crf string}{
  {"","veryfast","23"},{timeline.EncodingStandard,"veryfast","23"},
  {timeline.EncodingEconomy,"veryfast","28"},{timeline.EncodingHigh,"fast","18"},
 }{
  p:=timeline.Project{EncodingProfile:tc.profile}
  want:=[]string{"-c:v","libx264","-threads","2","-preset",tc.preset,"-crf",tc.crf,"-pix_fmt","yuv420p"}
  if got:=encoderArgs(p);!reflect.DeepEqual(got,want){t.Fatalf("%q: %v",tc.profile,got)}
 }
}

func TestRenderEncodingProfiles(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.mp4")
 if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","testsrc2=s=160x90:r=30:d=2","-c:v","libx264","-threads","1",input).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
 for _,profile:=range []timeline.EncodingProfile{timeline.EncodingEconomy,timeline.EncodingStandard,timeline.EncodingHigh}{
  p:=timeline.Project{Version:1,Width:160,Height:90,FPS:30,EncodingProfile:profile,Clips:[]timeline.Clip{{MediaID:"test",DurationMS:1000}}}
  e:=Engine{Sources:source(input)}
  output:=filepath.Join(dir,string(profile)+".mp4")
  if err:=e.Render(context.Background(),p,output);err!=nil{t.Fatal(profile,err)}
  if err:=verifyFrames(context.Background(),output,30);err!=nil{t.Fatal(profile,err)}
  // Exercise the same profile through the final transition encoder.
  p.Clips=append(p.Clips,timeline.Clip{MediaID:"test",StartMS:1000,DurationMS:1000,CrossfadeMS:400})
  output=filepath.Join(dir,string(profile)+"-transition.mp4")
  if err:=e.Render(context.Background(),p,output);err!=nil{t.Fatal(profile,err)}
  if err:=verifyFrames(context.Background(),output,48);err!=nil{t.Fatal(profile,err)}
 }
}
