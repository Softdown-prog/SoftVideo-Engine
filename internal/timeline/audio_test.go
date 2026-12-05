package timeline

import "testing"

func TestAudioValidation(t *testing.T){
 p:=Project{Version:1,Width:180,Height:320,FPS:30,Clips:[]Clip{{MediaID:"x",DurationMS:1000}}}
 if p.HasAudio()||Validate(p)!=nil{t.Fatal("legacy behavior changed")}
 p.AudioMode="original";p.OriginalVolume=50;p.SoundtrackID="music";p.SoundtrackVolume=25
 if !p.HasAudio()||Validate(p)!=nil{t.Fatal("valid audio rejected")}
 for _,mutate:=range []func(*Project){
  func(p *Project){p.AudioMode="arbitrary"},
  func(p *Project){p.OriginalVolume=-1},
  func(p *Project){p.SoundtrackVolume=201},
  func(p *Project){p.SoundtrackID="../music"},
  func(p *Project){p.SoundtrackID=""},
 }{q:=p;mutate(&q);if Validate(q)==nil{t.Fatal("invalid audio accepted")}}
}
