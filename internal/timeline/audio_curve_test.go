package timeline

import "testing"

func TestAudioCurveValidation(t *testing.T){
 p:=Project{Version:1,Width:160,Height:90,FPS:30,AudioMode:"original",Clips:[]Clip{{MediaID:"a",DurationMS:1000},{MediaID:"b",DurationMS:1000,CrossfadeMS:400}}}
 for _,name:=range AudioCurves(){
  p.Clips[1].AudioCurve=AudioCurve(name)
  if err:=Validate(p);err!=nil{t.Fatal(name,err)}
 }
 for _,bad:=range []AudioCurve{"tri","qsin","linear:c1=exp","unknown"}{
  p.Clips[1].AudioCurve=bad
  if Validate(p)==nil{t.Fatal("accepted",bad)}
 }
 p.Clips[1].AudioCurve=AudioCurveSmooth
 p.AudioMode="mute"
 if Validate(p)==nil{t.Fatal("curve on muted project")}
 p.AudioMode="original";p.Clips[1].CrossfadeMS=0
 if Validate(p)==nil{t.Fatal("curve without transition")}
 p.Clips[1].AudioCurve="";p.Clips[0].AudioCurve=AudioCurveLinear
 if Validate(p)==nil{t.Fatal("curve on first clip")}
}

func TestTransitionPresets(t *testing.T){
 presets:=TransitionPresets()
 if len(presets)!=3{t.Fatal(len(presets))}
 for _,fps:=range []int{25,30,60}{
  for _,preset:=range presets{
   p:=Project{Version:1,Width:160,Height:90,FPS:fps,AudioMode:"original",Clips:[]Clip{{MediaID:"a",DurationMS:2000},{MediaID:"b",DurationMS:2000,CrossfadeMS:preset.CrossfadeMS,AudioCurve:preset.AudioCurve}}}
   if err:=Validate(p);err!=nil{t.Fatal(fps,preset,err)}
  }
 }
 presets[0].CrossfadeMS=9999
 if TransitionPresets()[0].CrossfadeMS!=200{t.Fatal("catalog mutated")}
}
