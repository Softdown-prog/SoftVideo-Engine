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

type audioSources map[string]string
func(s audioSources)Source(id string)(string,error){return s[id],nil}

func TestAudioRender(t *testing.T){
 dir:=t.TempDir()
 with:=filepath.Join(dir,"with.mp4")
 silent:=filepath.Join(dir,"silent.mp4")
 music:=filepath.Join(dir,"music.wav")
 run:=func(args ...string){t.Helper();if b,e:=exec.Command("ffmpeg",append([]string{"-v","error"},args...)...).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}}
 run("-f","lavfi","-i","color=blue:s=160x90:r=30:d=1","-f","lavfi","-i","sine=frequency=440:sample_rate=48000:duration=1","-c:v","mpeg4","-c:a","aac","-shortest",with)
 run("-f","lavfi","-i","color=blue:s=160x90:r=30:d=1","-c:v","mpeg4",silent)
 run("-f","lavfi","-i","sine=frequency=880:sample_rate=48000:duration=2",music)
 e:=Engine{Sources:audioSources{"with":with,"silent":silent,"music":music}}
 p:=timeline.Project{Version:1,Width:90,Height:160,FPS:30,AudioMode:"original",Clips:[]timeline.Clip{{MediaID:"with",DurationMS:1000},{MediaID:"silent",DurationMS:1000}}}
 measure:=func(name string,p timeline.Project)(float64,float64){
  t.Helper();out:=filepath.Join(dir,name+".mp4")
  if err:=e.Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
  b,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:a:0","-ac","1","-ar","48000","-f","s16le","-").Output();if err!=nil{t.Fatal(err)}
  rms:=func(start,end int)float64{
   if len(b)<end*2{t.Fatalf("audio too short: %d",len(b))}
   sum:=0.0;for i:=start;i<end;i++{v:=float64(int16(binary.LittleEndian.Uint16(b[2*i:])))/32768;sum+=v*v}
   return math.Sqrt(sum/float64(end-start))
  }
  return rms(12000,36000),rms(60000,84000)
 }
 a,b:=measure("original",p)
 if a<0.02||b>0.005{t.Fatalf("original/silence RMS %f %f",a,b)}
 p.OriginalVolume=50
 c,_:=measure("half",p)
 if c/a<0.40||c/a>0.60{t.Fatalf("volume ratio %f",c/a)}
 p.AudioMode="mute";p.SoundtrackID="music";p.SoundtrackVolume=50
 a,b=measure("music",p)
 if a<0.015||b<0.015{t.Fatalf("missing soundtrack %f %f",a,b)}
 p.AudioMode="original"
 a,b=measure("mixed",p)
 if a<=b||b<0.015{t.Fatalf("missing mixed audio %f %f",a,b)}
 p.AudioMode="";p.SoundtrackID="";p.SoundtrackVolume=0
 out:=filepath.Join(dir,"legacy.mp4")
 if err:=e.Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
 ok,err:=hasAudio(context.Background(),out);if err!=nil||ok{t.Fatalf("legacy should be silent %v %v",ok,err)}
}
