package render

import (
 "context"
 "encoding/binary"
 "encoding/json"
 "math"
 "strconv"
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
   // AAC-LC encodes 1024 samples per frame. The concat remux may expose
   // encoder priming plus the final frame's padding to the PCM decoder.
   // Bound that overhead independently from the actual MP4 stream timings.
   const samples=48000
   const aacFrame=1024
   if err!=nil||len(pcm)%2!=0||len(pcm)/2<samples-aacFrame||len(pcm)/2>samples+2*aacFrame{t.Fatal("audio sample count exceeds AAC padding allowance",len(pcm),err)}
   verifySpeedAVTiming(t,out)

   // Count positive zero crossings in a half-second central window.
   count:=0;prev:=int16(0)
   for i:=12000;i<36000;i++{v:=int16(binary.LittleEndian.Uint16(pcm[i*2:]));if prev<0&&v>=0{count++};prev=v}
   if count<205||count>235{t.Fatal("pitch changed",count)}
   // Inspect decoded frames without CFR conversion: the AAC concat remux
   // can offset video PTS by encoder priming, which otherwise inserts a frame.
   raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-vf","scale=2:2,format=rgb24","-fps_mode","passthrough","-f","rawvideo","-threads","1","-").Output()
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

func verifySpeedAVTiming(t *testing.T,path string){
 t.Helper()
 raw,err:=exec.Command("ffprobe","-v","error","-show_entries","stream=codec_type,start_time,duration","-of","json",path).Output()
 if err!=nil{t.Fatal(err)}
 var probe struct{Streams []struct{Kind string `json:"codec_type"`;Start string `json:"start_time"`;Duration string `json:"duration"`} `json:"streams"`}
 if err=json.Unmarshal(raw,&probe);err!=nil{t.Fatal(err)}
 type interval struct{start,duration float64}
 tracks:=map[string]interval{}
 for _,s:=range probe.Streams{
  if s.Kind!="audio"&&s.Kind!="video"{continue}
  start,e1:=strconv.ParseFloat(s.Start,64)
  duration,e2:=strconv.ParseFloat(s.Duration,64)
  if e1!=nil||e2!=nil||math.IsNaN(start)||math.IsNaN(duration)||math.IsInf(start,0)||math.IsInf(duration,0)||duration<=0{t.Fatal("invalid stream timing",s)}
  tracks[s.Kind]=interval{start,duration}
 }
 v,vok:=tracks["video"];a,aok:=tracks["audio"]
 const frame=1.0/30
 if !vok||!aok||math.Abs(v.duration-1)>0.001||math.Abs(a.duration-1)>frame||math.Abs(v.start-a.start)>frame||math.Abs(v.start+v.duration-a.start-a.duration)>frame{t.Fatal("audio/video timing differs by more than one output frame",tracks)}
}
