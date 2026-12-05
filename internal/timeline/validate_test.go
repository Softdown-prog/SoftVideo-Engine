package timeline

import "testing"

func TestValidate(t *testing.T) {
 valid := Project{Version:1,Width:1080,Height:1920,FPS:30,Clips:[]Clip{{MediaID:"game_1",StartMS:0,DurationMS:15000}}}
 if err:=Validate(valid); err!=nil {t.Fatal(err)}
 cases:=[]Project{
  {},
  {Version:1,Width:1081,Height:1920,FPS:30,Clips:valid.Clips},
  {Version:1,Width:1080,Height:1920,FPS:61,Clips:valid.Clips},
  {Version:1,Width:1080,Height:1920,FPS:30,Clips:[]Clip{{MediaID:"../secret",DurationMS:1}}},
  {Version:1,Width:1080,Height:1920,FPS:30,Clips:[]Clip{{MediaID:"x",DurationMS:-1}}},
  {Version:1,Width:1080,Height:1920,FPS:30,Clips:[]Clip{{MediaID:"x",DurationMS:3600000},{MediaID:"y",DurationMS:1}}},
 }
 for i,p:=range cases {if Validate(p)==nil {t.Errorf("invalid case %d accepted",i)}}
}
