package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestMotionBatchSchema(t *testing.T){
 props:=schemaFor(reflect.TypeOf(timeline.Clip{}))["properties"].(map[string]any)
 for _,k:=range []string{"speed","crop_percent","crop_x","crop_y","motion_curve"}{if props[k]==nil{t.Fatal(k)}}
 if props["motion_curve"].(schema)["enum"]==nil||props["speed"].(schema)["anyOf"]==nil{t.Fatal(props)}
}
