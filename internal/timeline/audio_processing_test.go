package timeline

import "testing"

func TestAdvancedAudio(t *testing.T){
 p:=Project{Version:1,Width:160,Height:96,FPS:30,AudioMode:"original",SoundtrackID:"music",EQBass:3,EQMid:-2,EQTreble:6,AudioDenoise:12,LoudnessLUFS:-16,Ducking:60,Clips:[]Clip{{MediaID:"v",DurationMS:1000},{MediaID:"v",DurationMS:1000,CrossfadeMS:400}},SoundEffects:[]SoundEffect{{MediaID:"fx",AtMS:1000,DurationMS:500,Volume:70,FadeInMS:100,FadeOutMS:200}}}
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 if p.OutputDurationMS()!=1600||!p.HasAudio()||!p.HasAdvancedAudio(){t.Fatal(p)}
 for _,change:=range []func(*Project){
  func(q *Project){q.EQBass=13},
  func(q *Project){q.EQMid=-13},
  func(q *Project){q.AudioDenoise=5},
  func(q *Project){q.AudioDenoise=25},
  func(q *Project){q.LoudnessLUFS=-13},
  func(q *Project){q.Ducking=101},
  func(q *Project){q.SoundtrackID=""},
  func(q *Project){q.AudioMode="mute"},
  func(q *Project){q.SoundEffects[0].AtMS=1200},
  func(q *Project){q.SoundEffects[0].MediaID="../fx"},
  func(q *Project){q.SoundEffects[0].StartMS=3600000},
  func(q *Project){q.SoundEffects[0].Volume=201},
  func(q *Project){q.SoundEffects[0].FadeOutMS=450},
  func(q *Project){q.SoundEffects=make([]SoundEffect,9)},
 }{q:=p.Clone();change(&q);if Validate(q)==nil{t.Fatal("invalid audio accepted",q)}}
 if p.SoundEffects[0].AtMS!=1000{t.Fatal("clone shares sound effects")}
 q:=Project{Version:1,Width:160,Height:96,FPS:30,Clips:[]Clip{{MediaID:"v",DurationMS:1000}},SoundEffects:[]SoundEffect{{MediaID:"fx",AtMS:100,DurationMS:400}}}
 if err:=Validate(q);err!=nil||!q.HasAudio(){t.Fatal(err)}
 q.SoundEffects=nil;q.LoudnessLUFS=-16
 if Validate(q)==nil{t.Fatal("normalization without audio accepted")}
}
