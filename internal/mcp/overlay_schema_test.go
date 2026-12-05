package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestOverlaySchema(t *testing.T){
 props:=schemaFor(reflect.TypeOf(timeline.Project{}))["properties"].(map[string]any)
 s,ok:=props["overlay_opacity"].(schema)
 if !ok||s["maximum"]!=100{t.Fatal(s)}
 for _,name:=range []string{"overlay_id","overlay_x","overlay_y","overlay_width","overlay_height"}{if props[name]==nil{t.Fatal(name)}}
}
