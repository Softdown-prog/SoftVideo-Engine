package timeline

import "testing"

func TestReframe(t *testing.T){
 p:=Project{Version:1,Width:160,Height:96,FPS:30,Clips:[]Clip{{MediaID:"test",DurationMS:1000,CropPercent:50,CropX:100,CropY:-100,ZoomFrom:120,ZoomTo:150}}}
 for _,curve:=range MotionCurves(){p.Clips[0].MotionCurve=MotionCurve(curve);if err:=Validate(p);err!=nil{t.Fatal(curve,err)}}
 for _,change:=range []func(*Clip){
  func(c *Clip){c.CropPercent=49},func(c *Clip){c.CropPercent=101},func(c *Clip){c.CropPercent=100},func(c *Clip){c.CropX=101},func(c *Clip){c.MotionCurve="custom"},func(c *Clip){c.ZoomFrom=0;c.ZoomTo=0},
 }{
  q:=p.Clone();change(&q.Clips[0]);if Validate(q)==nil{t.Fatal("invalid reframe accepted",q.Clips[0])}
 }
}
