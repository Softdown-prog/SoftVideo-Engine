package timeline

import (
 "strings"
 "testing"
)
func TestSafeCaptionLayout(t *testing.T){
 p:=Project{Version:1,Width:720,Height:1280,FPS:30,CaptionLayout:"safe",Clips:[]Clip{{MediaID:"test",DurationMS:1000,Captions:[]TimedCaption{{Text:"Um jogo novo para você explorar",Position:"center",Size:24,EndMS:1000},{Text:"TERRANIA",Position:"top",Size:24,EndMS:1000},{Text:"Jogue agora",Position:"bottom",Size:24,EndMS:1000}}}}}
 if err:=Validate(p);err!=nil{t.Fatal(err)}
 s,err:=p.CaptionText(p.Clips[0].Captions[0].Text,"center",24)
 if err!=nil||!strings.Contains(s,"\n"){t.Fatal(s,err)}
 for _,text:=range []string{strings.Repeat("W",100),"🚀",strings.Repeat("palavra ",20)}{
  if _,err:=p.CaptionText(text,"center",24);err==nil{t.Fatal("accepted overflowing text",text)}
 }
 q:=p.Clone();q.Clips[0].Captions[1].Position="center"
 if Validate(q)==nil{t.Fatal("overlapping center captions")}
 q=p.Clone();q.CaptionLayout=""
 if Validate(q)==nil{t.Fatal("center outside safe mode")}
 q=p.Clone();q.Clips[0].Captions[0].FadeInMS=200
 if Validate(q)==nil{t.Fatal("fade with box accepted")}
 q.CaptionBoxMode="none";q.Clips[0].Captions[0].Color="FFFF00"
 if err:=Validate(q);err!=nil{t.Fatal(err)}
 q.Clips[0].Captions[0].FadeOutMS=900
 if Validate(q)==nil{t.Fatal("overlapping fades")}
}
