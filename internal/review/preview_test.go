package review

import (
 "context"
 "encoding/json"
 "errors"
 "os"
 "os/exec"
 "path/filepath"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
)

func TestPreview(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.mp4")
 run:=func(args ...string){t.Helper();if b,e:=exec.Command("ffmpeg",append([]string{"-v","error"},args...)...).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}}
 run("-f","lavfi","-i","color=blue:s=160x90:r=30:d=2","-f","lavfi","-i","sine=frequency=440:sample_rate=48000:duration=2","-c:v","libx264","-threads","1","-c:a","aac","-shortest",input)
 x:=New()
 verify:=func(path string,at,length int64,audio bool,wantDuration int64){
  t.Helper()
  b,err:=x.Preview(context.Background(),path,at,length,128);if err!=nil{t.Fatal(err)}
  if len(b)<100||int64(len(b))>=maxPreviewBytes{t.Fatal("invalid preview size")}
  out:=filepath.Join(dir,"result.mp4")
  if err=os.WriteFile(out,b,0600);err!=nil{t.Fatal(err)}
  raw,err:=(media.FFprobe{}).Probe(context.Background(),out);if err!=nil{t.Fatal(err)}
  var info struct{Streams []struct{
   Type string `json:"codec_type"`
   Codec string `json:"codec_name"`
   Width int `json:"width"`
   Height int `json:"height"`
   FPS string `json:"r_frame_rate"`
  } `json:"streams"`}
  if err=json.Unmarshal(raw,&info);err!=nil{t.Fatal(err)}
  v,a:=false,false
  for _,s:=range info.Streams{if s.Type=="video"{v=s.Codec=="h264"&&s.Width==128&&s.Height==72&&s.FPS=="15/1"};if s.Type=="audio"{a=s.Codec=="aac"}}
  if !v||a!=audio{t.Fatalf("incorrect streams: %s",raw)}
  d,err:=videoDuration(context.Background(),out);if err!=nil||d<wantDuration-100||d>wantDuration+100{t.Fatal(d,err)}
 }
 verify(input,500,1000,true,1000)
 silent:=filepath.Join(dir,"silent.mp4")
 run("-i",input,"-c:v","copy","-an",silent)
 verify(silent,1500,1000,false,500)
 for _,tc:=range []struct{at,length int64;edge int}{{-1,1000,128},{0,249,128},{0,30001,128},{0,1000,481},{0,1000,129}}{
  if _,err:=x.Preview(context.Background(),input,tc.at,tc.length,tc.edge);!errors.Is(err,ErrInvalid){t.Fatal(err)}
 }
 if _,err:=x.Preview(context.Background(),input,2500,1000,128);!errors.Is(err,ErrNoFrame){t.Fatal(err)}
 x.slot<-struct{}{}
 if _,err:=x.Preview(context.Background(),input,0,1000,128);!errors.Is(err,ErrBusy){t.Fatal(err)}
 <-x.slot
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,err:=x.Preview(ctx,input,0,1000,128);err==nil{t.Fatal("cancel ignored")}
}
