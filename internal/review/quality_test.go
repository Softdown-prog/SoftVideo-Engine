package review

import (
 "context"
 "errors"
 "os/exec"
 "path/filepath"
 "testing"
)

func TestQualityParser(t *testing.T){
 logs:="[Parsed_blackdetect_1 @ x] black_start:0 black_end:1 black_duration:1\n[freezedetect @ x] lavfi.freezedetect.freeze_start: 1\n[silencedetect @ x] silence_start: 0.5\n[silencedetect @ x] silence_end: 3.02 | silence_duration: 2.52\nnot a filter black_start:0 black_end:2\n"
 got:=parseQuality(logs,3000,3000,true)
 want:=[]Interval{{Kind:"black",StartMS:0,EndMS:1000},{Kind:"silence",StartMS:500,EndMS:3000},{Kind:"freeze",StartMS:1000,EndMS:3000,EndInferred:true}}
 if len(got)!=len(want){t.Fatal(got)}
 for i:=range want{if got[i]!=want[i]{t.Fatalf("got %+v want %+v",got[i],want[i])}}
 if got=parseQuality("",1000,1000,false);got==nil||len(got)!=0{t.Fatal(got)}
}

func TestQualityRealVideo(t *testing.T){
 dir:=t.TempDir()
 path:=filepath.Join(dir,"input.mp4")
 run:=func(args ...string){t.Helper();if b,e:=exec.Command("ffmpeg",append([]string{"-v","error"},args...)...).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}}
 run("-f","lavfi","-i","color=black:s=160x90:r=30:d=1","-f","lavfi","-i","color=red:s=160x90:r=30:d=2","-f","lavfi","-i","anullsrc=r=48000:cl=stereo:d=3","-filter_complex","[0:v][1:v]concat=n=2:v=1:a=0[v]","-map","[v]","-map","2:a","-c:v","libx264","-threads","1","-c:a","aac",path)
 x:=New()
 report,err:=x.Quality(context.Background(),path);if err!=nil{t.Fatal(err)}
 if report.Partial||!report.HasAudio||report.ScannedMS<2990||report.ScannedMS>3050{t.Fatal(report)}
 found:=map[string]bool{}
 for _,a:=range report.Intervals{
  if a.EndMS>report.ScannedMS||a.StartMS<0||a.EndMS<=a.StartMS{t.Fatal(a)}
  switch a.Kind{case "black":if a.StartMS==0&&a.EndMS>=900{found[a.Kind]=true};case "freeze":if a.StartMS>=900&&a.StartMS<=1100&&a.EndMS>=2900{found[a.Kind]=true};case "silence":if a.StartMS<100&&a.EndMS>=2900{found[a.Kind]=true}}
 }
 for _,k:=range []string{"black","freeze","silence"}{if !found[k]{t.Fatalf("missing %s: %+v",k,report)}}
 silent:=filepath.Join(dir,"no-audio.mp4")
 run("-i",path,"-c:v","copy","-an",silent)
 report,err=x.Quality(context.Background(),silent);if err!=nil||report.HasAudio{t.Fatal(report,err)}
 for _,a:=range report.Intervals{if a.Kind=="silence"{t.Fatal("no audio is not a silence interval")}}
 x.slot<-struct{}{}
 if _,err=x.Quality(context.Background(),path);!errors.Is(err,ErrBusy){t.Fatal(err)}
 <-x.slot
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,err=x.Quality(ctx,path);err==nil{t.Fatal("cancel ignored")}
}
