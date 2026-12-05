package render

import (
 "context"
 "os"
 "os/exec"
 "path/filepath"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestCrossfadeRender(t *testing.T){
 dir:=t.TempDir()
 sources:=audioSources{}
 for _,color:=range []string{"red","blue","green"}{
  path:=filepath.Join(dir,color+".mp4")
  cmd:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color="+color+":s=160x90:r=30:d=1","-f","lavfi","-i","sine=frequency=440:sample_rate=48000:duration=1","-c:v","mpeg4","-c:a","aac","-shortest",path)
  if b,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
  sources[color]=path
 }
 p:=timeline.Project{Version:1,Width:160,Height:90,FPS:30,AudioMode:"original",Clips:[]timeline.Clip{{MediaID:"red",DurationMS:1000},{MediaID:"blue",DurationMS:1000,CrossfadeMS:400},{MediaID:"green",DurationMS:1000}}}
 e:=Engine{Sources:sources}
 out:=filepath.Join(dir,"out.mp4")
 if err:=e.Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
 if err:=verifyFrames(context.Background(),out,78);err!=nil{t.Fatal(err)}
 ok,err:=hasAudio(context.Background(),out);if err!=nil||!ok{t.Fatal("missing audio",err)}
 raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:v:0","-vf","scale=1:1,format=rgb24","-f","rawvideo","-threads","1","-").Output()
 if err!=nil||len(raw)<78*3{t.Fatal("missing frames",err,len(raw))}
 mid:=raw[24*3:25*3]
 if mid[0]<60||mid[2]<60{t.Fatalf("expected blend: %v",mid)}
 if raw[60*3+1]<80{t.Fatal("missing third scene")}
 pcm,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:a:0","-ac","1","-ar","48000","-f","s16le","-").Output()
 if err!=nil||len(pcm)<124000*2||len(pcm)>126000*2{t.Fatalf("audio duration mismatch: %d %v",len(pcm),err)}
 p.AudioMode="mute"
 p.Clips[2].CrossfadeMS=200
 silent:=filepath.Join(dir,"silent.mp4")
 if err=e.Render(context.Background(),p,silent);err!=nil{t.Fatal(err)}
 if err=verifyFrames(context.Background(),silent,72);err!=nil{t.Fatal(err)}
 p.Clips[2].DurationMS=2000
 bad:=filepath.Join(dir,"bad.mp4")
 if err=e.Render(context.Background(),p,bad);err==nil{t.Fatal("short source accepted")}
 if _,err=os.Stat(bad);!os.IsNotExist(err){t.Fatal("partial result published")}
}
