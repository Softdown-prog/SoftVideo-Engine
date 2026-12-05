package timeline

import "testing"

func TestTransitionKinds(t *testing.T){
 p:=Project{Version:1,Width:160,Height:90,FPS:30,Clips:[]Clip{{MediaID:"a",DurationMS:1000},{MediaID:"b",DurationMS:1000,CrossfadeMS:400}}}
 seen:=map[string]bool{}
 for _,name:=range TransitionKinds(){
  if seen[name]{t.Fatal("duplicate",name)};seen[name]=true
  p.Clips[1].TransitionKind=TransitionKind(name)
  if err:=Validate(p);err!=nil{t.Fatal(name,err)}
  filter,err:=p.Clips[1].TransitionKind.XFadeName()
  if err!=nil||filter==""||(name!=""&&filter!=name){t.Fatal(name,filter,err)}
 }
 if len(seen)!=12{t.Fatal("expected 11 effects and legacy default")}
 for _,bad:=range []TransitionKind{"custom","fade:duration=99","wipeleft;null","Fade"}{
  p.Clips[1].TransitionKind=bad
  if Validate(p)==nil{t.Fatal("accepted",bad)}
  if _,err:=bad.XFadeName();err==nil{t.Fatal("unsafe filter accepted")}
 }
 p.Clips[1].TransitionKind=TransitionFade
 p.Clips[1].CrossfadeMS=0
 if Validate(p)==nil{t.Fatal("transition without overlap")}
 p.Clips[1].TransitionKind=""
 p.Clips[0].TransitionKind=TransitionBlack
 if Validate(p)==nil{t.Fatal("transition on first clip")}
}
