package timeline

import (
 "strings"
 "testing"
)
func TestOverlayValidation(t *testing.T){
 p:=Project{Version:1,Width:1080,Height:1920,FPS:30,OverlayID:strings.Repeat("a",32),OverlayX:20,OverlayY:40,OverlayWidth:200,OverlayHeight:100,OverlayOpacity:50,Clips:[]Clip{{MediaID:"test",DurationMS:1000}}}
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 for _,change:=range []func(*Project){
  func(q *Project){q.OverlayID=""},
  func(q *Project){q.OverlayID="../logo.png"},
  func(q *Project){q.OverlayWidth=0},
  func(q *Project){q.OverlayHeight=1026},
  func(q *Project){q.OverlayX=901},
  func(q *Project){q.OverlayY=-2},
  func(q *Project){q.OverlayX=1000},
  func(q *Project){q.OverlayOpacity=101},
  func(q *Project){q.OverlayOpacity=-1},
  func(q *Project){q.FPS=60},
  func(q *Project){q.Clips=append([]Clip(nil),q.Clips...);q.Clips[0].DurationMS=120001},
 }{q:=p;change(&q);if Validate(q)==nil{t.Fatal("invalid overlay accepted",q)}}
}
