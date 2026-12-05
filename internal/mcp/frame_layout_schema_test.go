package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestFrameLayoutSchema(t *testing.T){
 p:=schemaFor(reflect.TypeOf(timeline.Project{}))["properties"].(map[string]any)
 for _,k:=range []string{"margin_top","margin_right","margin_bottom","margin_left","border_width"}{
  s,ok:=p[k].(schema)
  if !ok||s["multipleOf"]!=2{t.Fatal(k,s)}
 }
 for _,k:=range []string{"align_x","align_y"}{
  s,ok:=p[k].(schema)
  if !ok||s["enum"]==nil{t.Fatal(k,s)}
 }
}
