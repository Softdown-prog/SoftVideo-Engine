package timeline

import "testing"

func TestTimedCaptions(t *testing.T){
 p:=Project{Version:1,Width:1080,Height:1920,FPS:30,Clips:[]Clip{{MediaID:"x",DurationMS:3000,Captions:[]TimedCaption{{Text:"TERRANIA 100%",StartMS:0,EndMS:1000},{Text:"Ação\nAventura",StartMS:1000,EndMS:2000},{Text:"Jogue agora",StartMS:500,EndMS:2500,Position:"top"}}}}}
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 for _,mutate:=range []func(*Project){
  func(p *Project){p.Clips[0].Captions[0].Text="  "},
  func(p *Project){p.Clips[0].Captions[0].Text="a\x00b"},
  func(p *Project){p.Clips[0].Captions[0].Text="a\nb\nc\nd"},
  func(p *Project){p.Clips[0].Captions[0].StartMS=-1},
  func(p *Project){p.Clips[0].Captions[0].EndMS=1100},
  func(p *Project){p.Clips[0].Captions[2].EndMS=3001},
  func(p *Project){p.Clips[0].Captions[0].Position="left"},
  func(p *Project){p.Clips[0].Caption="legacy"},
  func(p *Project){p.Clips[0].Captions=make([]TimedCaption,17)},
 }{q:=p.Clone();mutate(&q);if Validate(q)==nil{t.Fatal("invalid timed caption accepted")}}
 q:=p.Clone();q.Clips[0].Captions[0].Text="changed"
 if p.Clips[0].Captions[0].Text=="changed"{t.Fatal("shared caption storage")}
}
