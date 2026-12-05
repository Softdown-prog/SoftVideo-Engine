package timeline

import "testing"

func TestDetailValidation(t *testing.T){
 p:=Project{Version:1,Width:1080,Height:1920,FPS:30,Clips:[]Clip{{MediaID:"test",DurationMS:1000}}}
 for _,mode:=range ScaleModes(){
  p.Clips[0].ScaleMode=ScaleMode(mode)
  p.Clips[0].Sharpness=100;p.Clips[0].Denoise=100
  if err:=Validate(p);err!=nil{t.Fatal(mode,err)}
 }
 for _,c:=range []Clip{{Sharpness:-1},{Sharpness:101},{Denoise:-1},{Denoise:101},{ScaleMode:"neighbor:unsafe"},{ScaleMode:ScaleNearest,ZoomFrom:120}}{
  c.MediaID="test";c.DurationMS=1000;p.Clips[0]=c
  if err:=Validate(p);err==nil{t.Fatalf("accepted %+v",c)}
 }
 p.Clips[0]=Clip{MediaID:"test",DurationMS:1000,Sharpness:50}
 p.Width,p.Height=2160,3840
 if err:=Validate(p);err==nil{t.Fatal("detail pixel budget ignored")}
 p.Clips[0].Sharpness=0
 if err:=Validate(p);err!=nil{t.Fatal("legacy project rejected",err)}
}
