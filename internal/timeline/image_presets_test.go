package timeline

import (
 "encoding/json"
 "reflect"
 "testing"
)

func TestImagePresets(t *testing.T){
 presets:=ImagePresets()
 if len(presets)!=5{t.Fatal(len(presets))}
 ids:=map[string]bool{}
 original:=Clip{MediaID:"test",StartMS:500,DurationMS:1000,Caption:"original",Brightness:40,Contrast:30,Saturation:40,Gamma:20,Sharpness:80,Denoise:80,ScaleMode:ScaleLanczos}
 for _,preset:=range presets{
  if preset.ID==""||preset.Description==""||ids[preset.ID]{t.Fatal(preset)}
  ids[preset.ID]=true
  c:=preset.Settings.Apply(original)
  if c.MediaID!=original.MediaID||c.StartMS!=original.StartMS||c.DurationMS!=original.DurationMS||c.Caption!=original.Caption{t.Fatal("unrelated clip fields changed")}
  p:=Project{Version:1,Width:1080,Height:1920,FPS:30,Clips:[]Clip{c}}
  if err:=Validate(p);err!=nil{t.Fatal(preset.ID,err)}
  // JSON fragments explicitly reset every previous image setting.
  b,err:=json.Marshal(preset.Settings);if err!=nil{t.Fatal(err)}
  decoded:=original
  if err=json.Unmarshal(b,&decoded);err!=nil||!reflect.DeepEqual(c,decoded){t.Fatal("settings fragment mismatch",err)}
 }
 neutral:=presets[0].Settings.Apply(original)
 if neutral.Brightness!=0||neutral.Contrast!=0||neutral.Saturation!=0||neutral.Gamma!=0||neutral.Sharpness!=0||neutral.Denoise!=0||neutral.ScaleMode!=""{t.Fatal("neutral is not neutral")}
 pixel:=presets[1].Settings.Apply(original)
 if pixel.ScaleMode!=ScaleNearest||pixel.Sharpness!=0||pixel.Denoise!=0{t.Fatal("pixel art preset changed")}
 pixel.ZoomFrom=120
 if err:=Validate(Project{Version:1,Width:160,Height:90,FPS:30,Clips:[]Clip{pixel}});err==nil{t.Fatal("pixel art zoom conflict ignored")}
 presets[1].Settings.ScaleMode=ScaleLanczos
 if ImagePresets()[1].Settings.ScaleMode!=ScaleNearest{t.Fatal("catalog mutated")}
}
