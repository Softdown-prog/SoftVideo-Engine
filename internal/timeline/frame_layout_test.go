package timeline

import "testing"

func TestFrameLayout(t *testing.T){
 p:=Project{Version:1,Width:1080,Height:1920,FPS:30,MarginTop:360,MarginBottom:480,MarginLeft:20,MarginRight:40,BorderWidth:4,BorderColor:"ffcc00",AlignX:"right",AlignY:"top",Clips:[]Clip{{MediaID:"test",DurationMS:1000}}}
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 w,h,x,y:=p.FrameArea()
 if w!=1012||h!=1072||x!=24||y!=364{t.Fatal(w,h,x,y)}
 for _,mutate:=range []func(*Project){
  func(q *Project){q.Margin=2},
  func(q *Project){q.MarginTop=1025},
  func(q *Project){q.MarginLeft=3},
  func(q *Project){q.MarginBottom=-2},
  func(q *Project){q.BorderWidth=66},
  func(q *Project){q.BorderWidth=0},
  func(q *Project){q.BorderColor="red:unsafe"},
  func(q *Project){q.AlignX="iw"},
  func(q *Project){q.AlignY="left"},
  func(q *Project){q.MarginLeft=1024;q.MarginRight=1024},
 }{
  q:=p;mutate(&q)
  if err:=Validate(q);err==nil{t.Fatal("invalid layout accepted",q)}
 }
 legacy:=Project{Width:160,Height:90,Margin:8}
 w,h,x,y=legacy.FrameArea()
 if legacy.HasFrameLayout()||w!=144||h!=74||x!=8||y!=8{t.Fatal("legacy layout changed")}
}
