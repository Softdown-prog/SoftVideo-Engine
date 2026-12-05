package review

import (
 "context"
 "errors"
 "os/exec"
 "path/filepath"
 "testing"
)

func TestImageMetricsSampling(t *testing.T){
 path:=filepath.Join(t.TempDir(),"input.mp4")
 if b,e:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=black:s=160x90:r=30:d=1","-f","lavfi","-i","color=white:s=160x90:r=30:d=1","-filter_complex","[0:v][1:v]concat=n=2:v=1:a=0","-c:v","libx264","-threads","1",path).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 e:=New()
 report,err:=e.ImageMetrics(context.Background(),path,[]int64{200,1200})
 if err!=nil||len(report.Samples)!=2||report.Version!=1||report.MaxEdge!=320{t.Fatal(report,err)}
 a,b:=report.Samples[0],report.Samples[1]
 if a.AtMS!=200||b.AtMS!=1200||a.Width!=320||a.Height!=180||a.DarkPercent<98||b.BrightPercent<98||b.MeanLuma-a.MeanLuma<200{t.Fatal(report)}
 for _,times:=range [][]int64{nil,{-1},{0,0},{500,100},{3600001},make([]int64,9)}{
  if _,err=e.ImageMetrics(context.Background(),path,times);!errors.Is(err,ErrInvalid){t.Fatal(err)}
 }
 if _,err=e.ImageMetrics(context.Background(),path,[]int64{0,3000});!errors.Is(err,ErrNoFrame){t.Fatal(err)}
 e.slot<-struct{}{}
 if _,err=e.ImageMetrics(context.Background(),path,[]int64{0});!errors.Is(err,ErrBusy){t.Fatal(err)}
 <-e.slot
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,err=e.ImageMetrics(ctx,path,[]int64{0});err==nil{t.Fatal("cancel ignored")}
}
