package subtitles

import "testing"
func TestParse(t *testing.T){
 for _,tc:=range []struct{format,input string}{
  {"srt","1\r\n00:00:00,000 --> 00:00:01,000\r\nOlá\r\n\r\n2\r\n00:00:01,000 --> 00:00:02,000\r\nJogue agora"},
  {"vtt","WEBVTT\n\n00:00.000 --> 00:01.000\nOlá\n\n00:01.000 --> 00:02.000\nJogue agora"},
 }{
  cues,err:=Parse(tc.format,tc.input)
  if err!=nil||len(cues)!=2||cues[0].Text!="Olá"||cues[1].EndMS!=2000{t.Fatal(cues,err)}
 }
 for _,s:=range []string{"WEBVTT","WEBVTT\n\n00:00.000 --> 00:01.000 align:start\nX","WEBVTT\n\n00:00.000 --> 00:01.000\n<b>X</b>","WEBVTT\n\n00:00.000 --> 00:02.000\nX\n\n00:01.000 --> 00:03.000\nY","WEBVTT\n\n00:60.000 --> 00:61.000\nX"}{if _,err:=Parse("vtt",s);err==nil{t.Fatal("accepted",s)}}
}
