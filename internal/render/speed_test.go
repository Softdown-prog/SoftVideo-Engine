package render

import (
 "context"
 "encoding/binary"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestSpeedRender(t *testing.T){
 ctx:=context.Background()
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.mp4")
 if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=red:s=160x96:r=30:d=3,drawbox=x=0:y=0:w=160:h=96:color=blue:t=fill:enable='gte(t,0.75)'","-f","lavfi","-i","sine=frequency=440:sample_rate=48000:duration=3","-c:v","libx264","-threads","1","-c:a","aac","-shortest",input).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
 p:=timeline.Project{Version:1,Width:160,Height:96,FPS:30,AudioMode:"original",Clips:[]timeline.Clip{{MediaID:"test",DurationMS:1000}}}
 engine:=Engine{Sources:source(input)}
 for _,tc:=range []struct{speed timeline.PlaybackSpeed;blue bool}{{50,false},{75,false},{125,true},{150,true},{200,true}}{
  t.Run(strings.TrimSuffix(seconds(int64(tc.speed)*10),".000"),func(t *testing.T){
   p.Clips[0].Speed=tc.speed
   out:=filepath.Join(dir,"out.mp4")
   if err:=engine.Render(ctx,p,out);err!=nil{t.Fatal(err)}
   if err:=verifyFrames(ctx,out,30);err!=nil{t.Fatal(err)}
   pcm,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:a:0","-ac","1","-ar","48000","-f","s16le","-").Output()
   if err!=nil||len(pcm)<94000||len(pcm)>98000{t.Fatal("audio duration mismatch",len(pcm),err)}
   // Count positive zero crossings in a half-second central window.
   count:=0;prev:=int16(0)
   for i:=12000;i<36000;i++{v:=int16(binary.LittleEndian.Uint16(pcm[i*2:]));if prev<0&&v>=0{count++};prev=v}
   if count<205||count>235{t.Fatal("pitch changed",count)}
   raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-vf","scale=2:2,format=rgb24","-f","rawvideo","-threads","1","-").Output()
   if err!=nil||len(raw)!=360{t.Fatal(len(raw),err)}
   last:=raw[29*12:];if (last[2]>170)!=tc.blue||(!tc.blue&&last[0]<170){t.Fatal("wrong source endpoint",last)}
  })
 }
 p.Clips[0].Speed=50
 p.Clips=append(p.Clips,timeline.Clip{MediaID:"test",DurationMS:1000,Speed:200,CrossfadeMS:400,TransitionKind:timeline.TransitionFade})
 p.BackgroundMode=timeline.BackgroundGradient;p.Background="101010";p.BackgroundEnd="202020";p.Margin=8
 out:=filepath.Join(dir,"combined.mp4")
 if err:=engine.Render(ctx,p,out);err!=nil{t.Fatal(err)}
 if err:=verifyFrames(ctx,out,48);err!=nil{t.Fatal(err)}
}
