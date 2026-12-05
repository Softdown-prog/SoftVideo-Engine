package timeline

import "testing"

func TestBackgroundValidation(t *testing.T){
 p:=Project{Version:1,Width:1080,Height:1920,FPS:30,Background:"102030",BackgroundEnd:"f02010",BackgroundMode:BackgroundGradient,MarginTop:300,MarginBottom:400,Clips:[]Clip{{MediaID:"test",DurationMS:1000}}}
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 for _,change:=range []func(*Project){
  func(q *Project){q.BackgroundEnd=""},
  func(q *Project){q.Background=""},
  func(q *Project){q.BackgroundEnd="red:unsafe"},
  func(q *Project){q.BackgroundMode="custom"},
  func(q *Project){q.BackgroundMode=BackgroundSolid},
  func(q *Project){q.BackgroundBlur=1},
  func(q *Project){q.FPS=60},
  func(q *Project){q.Width=2160;q.Height=3840},
  func(q *Project){q.MarginTop=0;q.MarginBottom=0},
 }{
  q:=p;change(&q)
  if Validate(q)==nil{t.Fatal("accepted invalid background",q)}
 }
 p.BackgroundMode=BackgroundVideoBlur;p.BackgroundEnd="";p.BackgroundBlur=20
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 p.BackgroundBlur=21
 if Validate(p)==nil{t.Fatal("blur outside budget")}
 p.BackgroundBlur=0
 p.Clips[0].DurationMS=120001
 if Validate(p)==nil{t.Fatal("blur duration outside budget")}
 p.BackgroundMode=BackgroundSolid
 if err:=Validate(p);err!=nil{t.Fatal("solid background regression",err)}
}
