package timeline

import "testing"

func TestPlaybackSpeed(t *testing.T){
 p:=Project{Version:1,Width:160,Height:96,FPS:30,Clips:[]Clip{{MediaID:"test",DurationMS:1000}}}
 for _,speed:=range []PlaybackSpeed{0,50,75,100,125,150,200}{
  p.Clips[0].Speed=speed
  if err:=Validate(p);err!=nil{t.Fatal(speed,err)}
  want:=int64(speed)*10;if speed==0{want=1000}
  if p.Clips[0].SourceDurationMS()!=want{t.Fatal(speed,p.Clips[0].SourceDurationMS())}
 }
 for _,speed:=range []PlaybackSpeed{-1,49,201}{
  p.Clips[0].Speed=speed;if Validate(p)==nil{t.Fatal(speed)}
 }
 p.Clips[0].Speed=50;p.Clips[0].StartMS=3599500
 if err:=Validate(p);err!=nil{t.Fatal("source time incorrectly uses output duration",err)}
 p.Clips[0].Speed=200
 if Validate(p)==nil{t.Fatal("source end exceeds limit")}
 p.Clips[0].StartMS=0;p.Clips[0].DurationMS=999
 if Validate(p)==nil{t.Fatal("fractional output frame")}
 p.Clips[0].DurationMS=120000
 if Validate(p)==nil{t.Fatal("source budget exceeded")}
 p.Clips[0].DurationMS=1000;p.Width,p.Height=3840,2160
 if Validate(p)==nil{t.Fatal("pixel budget exceeded")}
}
