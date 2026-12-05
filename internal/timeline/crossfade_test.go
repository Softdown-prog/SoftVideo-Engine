package timeline

import "testing"

func TestCrossfadeValidation(t *testing.T){
 base:=Project{Version:1,Width:1080,Height:1920,FPS:30,Clips:[]Clip{{MediaID:"a",DurationMS:1000},{MediaID:"b",DurationMS:1000,CrossfadeMS:400},{MediaID:"c",DurationMS:1000}}}
 if err:=Validate(base);err!=nil{t.Fatal(err)}
 for _,mutate:=range []func(*Project){
  func(p *Project){p.Clips[0].CrossfadeMS=100},
  func(p *Project){p.Clips[1].CrossfadeMS=1000},
  func(p *Project){p.Clips[1].CrossfadeMS=333},
  func(p *Project){p.Clips[2].CrossfadeMS=600},
  func(p *Project){p.Clips[1].CrossfadeMS=-1},
  func(p *Project){p.Width=1920;p.Height=1920},
  func(p *Project){p.Clips[2].DurationMS=120000},
 }{p:=base;p.Clips=append([]Clip(nil),base.Clips...);mutate(&p);if Validate(p)==nil{t.Fatal("accepted invalid crossfade")}}
}
