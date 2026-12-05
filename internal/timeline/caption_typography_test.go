package timeline

import "testing"

func TestCaptionTypography(t *testing.T){
 p:=Project{Version:1,Width:180,Height:320,FPS:30,Clips:[]Clip{{MediaID:"test",DurationMS:1000}},CaptionFont:"serif_bold",CaptionColor:"FFFF00",CaptionStroke:2,CaptionStrokeColor:"000000",CaptionShadowX:2,CaptionShadowY:-2,CaptionShadowColor:"112233",CaptionBoxMode:"custom",CaptionBoxColor:"334455",CaptionBoxOpacity:40,CaptionBoxPadding:8,CaptionAlign:"right"}
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 for _,font:=range CaptionFonts(){q:=p;q.CaptionFont=CaptionFont(font);if err:=Validate(q);err!=nil{t.Fatal(font,err)}}
 for _,change:=range []func(*Project){
  func(q *Project){q.CaptionFont="../../font.ttf"},
  func(q *Project){q.CaptionColor="red:unsafe"},
  func(q *Project){q.CaptionAlign="x=w"},
  func(q *Project){q.CaptionStroke=9},
  func(q *Project){q.CaptionStroke=0},
  func(q *Project){q.CaptionShadowX=-9},
  func(q *Project){q.CaptionShadowX=0;q.CaptionShadowY=0},
  func(q *Project){q.CaptionBoxOpacity=101},
  func(q *Project){q.CaptionBoxPadding=33},
  func(q *Project){q.CaptionBoxMode="none"},
 }{q:=p;change(&q);if Validate(q)==nil{t.Fatal("invalid typography accepted",q)}}
 q:=Project{Version:1,Width:180,Height:320,FPS:30,Clips:p.Clips}
 if err:=Validate(q);err!=nil{t.Fatal("legacy regression",err)}
 q.CaptionBoxMode="none";if err:=Validate(q);err!=nil{t.Fatal(err)}
}
