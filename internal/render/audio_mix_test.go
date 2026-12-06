package render

import (
 "context"
 "encoding/binary"
 "math"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestAdvancedAudioMix(t *testing.T){
 ctx:=context.Background()
 dir:=t.TempDir()
 src,music,fx:=filepath.Join(dir,"video.mp4"),filepath.Join(dir,"music.wav"),filepath.Join(dir,"fx.wav")
 run:=func(args ...string){t.Helper();if b,err:=exec.Command("ffmpeg",append([]string{"-v","error"},args...)...).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}}
 run("-f","lavfi","-i","color=blue:s=160x96:r=30:d=4","-f","lavfi","-i","sine=frequency=440:sample_rate=48000:duration=4","-af","volume=4","-c:v","libx264","-threads","1","-c:a","aac","-shortest",src)
 run("-f","lavfi","-i","sine=frequency=880:sample_rate=48000:duration=4",music)
 run("-f","lavfi","-i","sine=frequency=1760:sample_rate=48000:duration=1",fx)
 engine:=Engine{Sources:audioSources{"video":src,"music":music,"fx":fx}}
 p:=timeline.Project{Version:1,Width:160,Height:96,FPS:30,AudioMode:"original",SoundtrackID:"music",SoundtrackVolume:100,Clips:[]timeline.Clip{{MediaID:"video",DurationMS:4000}}}
 render:=func(name string,p timeline.Project)[]byte{
  t.Helper()
  out:=filepath.Join(dir,name+".mp4")
  if err:=engine.Render(ctx,p,out);err!=nil{t.Fatal(err)}
  if err:=verifyFrames(ctx,out,120);err!=nil{t.Fatal(err)}
  pcm,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:a:0","-ac","1","-ar","48000","-f","s16le","-").Output()
  // The legacy reference mix can expose up to two AAC-LC frames of
  // padding/latency variation across FFmpeg versions. It is used only
  // as the amplitude reference; advanced mixes must also meet the
  // nominal stream duration independently of decoded padding.
  const want=4*48000*2
  const aacFrameBytes=1024*2
  minBytes:=want-aacFrameBytes
  if !p.HasAdvancedAudio(){minBytes=want-2*aacFrameBytes}
  if err!=nil||len(pcm)%2!=0||len(pcm)<minBytes||len(pcm)>want+2*aacFrameBytes{t.Fatal(name,"invalid audio duration",len(pcm),err)}
  if p.HasAdvancedAudio(){
   raw,err:=exec.Command("ffprobe","-v","error","-select_streams","a:0","-show_entries","stream=duration","-of","default=nw=1:nk=1",out).Output()
   if err!=nil{t.Fatal(name,err)}
   duration,err:=strconv.ParseFloat(strings.TrimSpace(string(raw)),64)
   if err!=nil||math.IsNaN(duration)||math.IsInf(duration,0)||math.Abs(duration-4)>0.005{t.Fatal(name,"advanced audio stream duration differs from timeline",duration,err)}
  }
  return pcm
 }
 amplitude:=func(pcm []byte,hz,start,end int)float64{
  t.Helper()
  re,im:=0.0,0.0
  for i:=start*48;i<end*48;i++{
   v:=float64(int16(binary.LittleEndian.Uint16(pcm[2*i:])))/32768
   a:=2*math.Pi*float64(hz*i)/48000
   re+=v*math.Cos(a);im+=v*math.Sin(a)
  }
  return 2*math.Hypot(re,im)/float64((end-start)*48)
 }
 base:=render("base",p)
 p.Ducking=100
 duck:=render("duck",p)
 if amplitude(duck,880,1500,2500)>=0.6*amplitude(base,880,1500,2500){t.Fatal("music was not attenuated")}
 if amplitude(duck,440,1500,2500)<0.8*amplitude(base,440,1500,2500){t.Fatal("original audio attenuated")}
 p.AudioMode="mute";p.SoundtrackID="";p.SoundtrackVolume=0;p.Ducking=0
 p.SoundEffects=[]timeline.SoundEffect{{MediaID:"fx",AtMS:1000,DurationMS:1000,FadeInMS:200,FadeOutMS:200}}
 effects:=render("effects",p)
 mid:=amplitude(effects,1760,1300,1700)
 if mid<0.04||amplitude(effects,1760,200,600)>0.005||amplitude(effects,1760,2500,2900)>0.005{t.Fatal("effect not placed correctly")}
 if amplitude(effects,1760,1020,1080)>0.6*mid||amplitude(effects,1760,1920,1980)>0.6*mid{t.Fatal("effect fades missing")}
 p.SoundEffects[0].Volume=50
 half:=render("half",p)
 ratio:=amplitude(half,1760,1300,1700)/mid
 if ratio<0.4||ratio>0.6{t.Fatal("effect gain",ratio)}
 p.SoundEffects=nil;p.AudioMode="original";p.EQMid=-6;p.AudioDenoise=6;p.LoudnessLUFS=-16
 _=render("normalized",p)
 out:=filepath.Join(dir,"normalized.mp4")
 log,err:=exec.Command("ffmpeg","-hide_banner","-i",out,"-vn","-af","ebur128=framelog=verbose","-f","null","-").CombinedOutput()
 if err!=nil{t.Fatal(err,string(log))}
 if level,err:=integratedLUFS(string(log));err!=nil||math.Abs(level+16)>2{t.Fatal("loudness outside tolerance",level,err)}
}
