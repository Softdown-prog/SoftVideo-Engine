package timeline

import (
 "encoding/json"
 "testing"
)

func TestColorAdjustments(t *testing.T){
 base:=Project{Version:1,Width:160,Height:90,FPS:30,Clips:[]Clip{{MediaID:"test",DurationMS:1000}}}
 for _,c:=range []Clip{
  {Brightness:-50,Contrast:-50,Saturation:-100,Gamma:-50},
  {Brightness:50,Contrast:50,Saturation:100,Gamma:100},
  {},
 }{
  c.MediaID="test";c.DurationMS=1000;base.Clips[0]=c
  if err:=Validate(base);err!=nil{t.Fatal(err)}
 }
 for _,c:=range []Clip{
  {Brightness:-51},{Brightness:51},{Contrast:-51},{Contrast:51},
  {Saturation:-101},{Saturation:101},{Gamma:-51},{Gamma:101},
 }{
  c.MediaID="test";c.DurationMS=1000;base.Clips[0]=c
  if err:=Validate(base);err==nil{t.Fatalf("accepted %+v",c)}
 }
 var p Project
 if err:=json.Unmarshal([]byte(`{"version":1,"width":160,"height":90,"fps":30,"clips":[{"media_id":"test","duration_ms":1000,"brightness":12,"contrast":-10,"saturation":20,"gamma":15}]}`),&p);err!=nil{t.Fatal(err)}
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 if p.Clips[0].Brightness!=12||p.Clips[0].Contrast!=-10||p.Clips[0].Saturation!=20||p.Clips[0].Gamma!=15{t.Fatal(p.Clips)}
}
