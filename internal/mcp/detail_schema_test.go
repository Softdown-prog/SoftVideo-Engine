package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestDetailSchema(t *testing.T){
 props:=schemaFor(reflect.TypeOf(timeline.Clip{}))["properties"].(map[string]any)
 for _,name:=range []string{"sharpness","denoise"}{
  s,ok:=props[name].(schema)
  if !ok||s["minimum"]!=0||s["maximum"]!=100||s["default"]!=0{t.Fatal(name,s)}
 }
 s,ok:=props["scale_mode"].(schema)
 if !ok||!reflect.DeepEqual(s["enum"],timeline.ScaleModes()){t.Fatal(s)}
}
