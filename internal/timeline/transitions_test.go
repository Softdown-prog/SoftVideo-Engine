package timeline

import "testing"

func TestFadeValidation(t *testing.T){
 p:=Project{Version:1,Width:180,Height:320,FPS:30,Clips:[]Clip{{MediaID:"x",DurationMS:2000}}}
 for _,tc:=range []struct{in,out int64;valid bool}{
  {0,0,true},{500,500,true},{1000,1000,true},{-1,0,false},{0,-1,false},{1001,1000,false},{10001,0,false},
 }{
  p.Clips[0].FadeInMS=tc.in;p.Clips[0].FadeOutMS=tc.out
  if (Validate(p)==nil)!=tc.valid{t.Errorf("unexpected validity for %d,%d",tc.in,tc.out)}
 }
}
