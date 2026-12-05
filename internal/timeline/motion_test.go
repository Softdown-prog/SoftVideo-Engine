package timeline

import "testing"

func TestMotionValidation(t *testing.T){
 p:=Project{Version:1,Width:1080,Height:1920,FPS:30,Clips:[]Clip{{MediaID:"x",DurationMS:1000}}}
 for _,tc:=range []struct{from,to,x,y int;valid bool}{
  {0,0,0,0,true},{100,150,100,-100,true},{200,100,0,0,true},{150,0,10,10,true},
  {99,150,0,0,false},{100,201,0,0,false},{100,100,1,0,false},{200,200,101,0,false},{200,200,0,-101,false},
 }{
  c:=&p.Clips[0];c.ZoomFrom=tc.from;c.ZoomTo=tc.to;c.PanX=tc.x;c.PanY=tc.y
  if (Validate(p)==nil)!=tc.valid{t.Errorf("unexpected result for %+v",tc)}
 }
 p.Clips[0]=Clip{MediaID:"x",DurationMS:1000,ZoomTo:150}
 p.Width=1920
 if Validate(p)==nil{t.Fatal("motion above pixel budget accepted")}
}
