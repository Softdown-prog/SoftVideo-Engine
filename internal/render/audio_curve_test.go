package render

import (
 "context"
 "encoding/binary"
 "math"
 "os/exec"
 "path/filepath"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestAudioCurvesRender(t *testing.T){
 dir:=t.TempDir()
 sources:=audioSources{}
 for _,tc:=range []struct{id,color,audio string}{
  {"tone","red","sine=frequency=440:sample_rate=48000:duration=1"},
  {"silent","blue","anullsrc=r=48000:cl=mono:d=1"},
 }{
  path:=filepath.Join(dir,tc.id+".mp4")
  if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color="+tc.color+":s=160x96:r=30:d=1","-f","lavfi","-i",tc.audio,"-c:v","libx264","-threads","1","-c:a","aac","-shortest",path).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
  sources[tc.id]=path
 }
 p:=timeline.Project{Version:1,Width:160,Height:96,FPS:30,AudioMode:"original",Margin:8,Background:"203040",Clips:[]timeline.Clip{{MediaID:"tone",DurationMS:1000,Caption:"FIRST",CaptionSize:12},{MediaID:"silent",DurationMS:1000,Caption:"SECOND",CaptionSize:12,CrossfadeMS:400,TransitionKind:timeline.TransitionWipeLeft}}}
 render:=func(curve timeline.AudioCurve)[]byte{
  t.Helper()
  p.Clips[1].AudioCurve=curve
  name:=string(curve);if name==""{name="legacy"}
  out:=filepath.Join(dir,name+".mp4")
  if err:=(Engine{Sources:sources}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
  if err:=verifyFrames(context.Background(),out,48);err!=nil{t.Fatal(err)}
  pcm,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:a:0","-ac","1","-ar","48000","-f","s16le","-").Output()
  if err!=nil||len(pcm)<148800||len(pcm)>158400{t.Fatal("audio duration mismatch",len(pcm),err)}
  return pcm
 }
 rms:=func(b []byte,start,end int)float64{
  var sum float64
  for i:=start*48;i<end*48;i++{x:=float64(int16(binary.LittleEndian.Uint16(b[i*2:])));sum+=x*x}
  return math.Sqrt(sum/float64((end-start)*48))
 }
 legacy:=render("")
 linear:=render(timeline.AudioCurveLinear)
 equal:=render(timeline.AudioCurveEqualPower)
 smooth:=render(timeline.AudioCurveSmooth)
 mid:=rms(linear,780,820)
 if mid<100||math.Abs(rms(legacy,780,820)-mid)>mid*0.05{t.Fatal("legacy linear changed")}
 if rms(equal,780,820)<mid*1.2{t.Fatal("equal power midpoint gain missing")}
 if rms(smooth,680,720)<rms(linear,680,720)*1.06{t.Fatal("smooth early gain missing")}
 for _,b:=range [][]byte{legacy,linear,equal,smooth}{
  if rms(b,1200,1300)>50||rms(b,100,200)<100{t.Fatal("incorrect audio endpoints")}
 }
}
