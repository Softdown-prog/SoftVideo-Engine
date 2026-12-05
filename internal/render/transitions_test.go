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

func TestFadeRender(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"source.mp4")
 cmd:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=white:s=160x90:r=30:d=2","-f","lavfi","-i","sine=frequency=440:sample_rate=48000:duration=2","-c:v","mpeg4","-c:a","aac","-shortest",input)
 if b,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 p:=timeline.Project{Version:1,Width:160,Height:90,FPS:30,AudioMode:"original",Clips:[]timeline.Clip{{MediaID:"x",DurationMS:2000,FadeInMS:500,FadeOutMS:500}}}
 out:=filepath.Join(dir,"out.mp4")
 if e:=(Engine{Sources:source(input)}).Render(context.Background(),p,out);e!=nil{t.Fatal(e)}
 pixels,e:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:v:0","-vf","scale=1:1,format=gray","-f","rawvideo","-threads","1","-").Output()
 if e!=nil{t.Fatal(e)}
 if len(pixels)<59{t.Fatalf("not enough frames: %d",len(pixels))}
 if pixels[0]>35||pixels[30]<220||pixels[58]>60{t.Fatalf("unexpected fade levels: %d %d %d",pixels[0],pixels[30],pixels[58])}
 pcm,e:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:a:0","-ac","1","-ar","48000","-f","s16le","-").Output()
 if e!=nil{t.Fatal(e)}
 rms:=func(start,end int)float64{
  if len(pcm)<end*2{t.Fatalf("audio too short: %d",len(pcm))}
  sum:=0.0
  for i:=start;i<end;i++{v:=float64(int16(binary.LittleEndian.Uint16(pcm[2*i:])))/32768;sum+=v*v}
  return math.Sqrt(sum/float64(end-start))
 }
 first,middle,last:=rms(0,2400),rms(36000,60000),rms(91200,93600)
 if middle<0.02||first>middle*0.25||last>middle*0.35{t.Fatalf("unexpected audio fades: %f %f %f",first,middle,last)}
}
