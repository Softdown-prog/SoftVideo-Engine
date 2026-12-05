package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestColorSchema(t *testing.T){
 props:=schemaFor(reflect.TypeOf(timeline.Clip{}))["properties"].(map[string]any)
 for _,tc:=range []struct{name string;lo,hi int}{{"brightness",-50,50},{"contrast",-50,50},{"saturation",-100,100},{"gamma",-50,100}}{
  s,ok:=props[tc.name].(schema)
  if !ok||s["minimum"]!=tc.lo||s["maximum"]!=tc.hi||s["default"]!=0{t.Fatalf("%s: %v",tc.name,s)}
 }
}
