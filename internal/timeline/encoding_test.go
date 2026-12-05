package timeline

import "testing"

func TestEncodingProfiles(t *testing.T){
 p:=Project{Version:1,Width:1080,Height:1920,FPS:30,Clips:[]Clip{{MediaID:"test",DurationMS:1000}}}
 for _,name:=range EncodingProfiles(){
  p.EncodingProfile=EncodingProfile(name)
  if err:=Validate(p);err!=nil{t.Fatalf("profile %q: %v",name,err)}
 }
 p.EncodingProfile="custom:crf=0"
 if err:=Validate(p);err==nil{t.Fatal("unrecognized profile accepted")}
 p.EncodingProfile=EncodingHigh
 p.Width,p.Height=2160,3840
 if err:=Validate(p);err==nil{t.Fatal("high profile exceeded pixel budget")}
 p.EncodingProfile=""
 if err:=Validate(p);err!=nil{t.Fatal("legacy dimensions changed",err)}
}
