package timeline

import "testing"

func TestHorizontalBlurBudget(t *testing.T){
 p:=Project{Version:1,Width:720,Height:1280,FPS:30,Clips:[]Clip{{MediaID:"a",DurationMS:4000},{MediaID:"b",DurationMS:4000,CrossfadeMS:1000,TransitionKind:TransitionHBlur},{MediaID:"c",DurationMS:4000,CrossfadeMS:1000,TransitionKind:TransitionHBlur}}}
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 for _,mutate:=range []func(*Project){
  func(q *Project){q.Clips[2].CrossfadeMS=1100},
  func(q *Project){q.FPS=60},
  func(q *Project){q.Width,q.Height=1080,1920},
  func(q *Project){q.Width,q.Height=640,1440},
 }{
  q:=p;q.Clips=append([]Clip(nil),p.Clips...);mutate(&q)
  if Validate(q)==nil{t.Fatal("accepted excessive blur budget",q)}
 }
 p.Width,p.Height=1080,1920
 p.Clips[1].TransitionKind=TransitionZoomIn;p.Clips[2].TransitionKind=TransitionCircleOpen
 if err:=Validate(p);err!=nil{t.Fatal("other effects unnecessarily restricted",err)}
}
