package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestCaptionInsetSchema(t *testing.T){
 props:=schemaFor(reflect.TypeOf(timeline.Project{}))["properties"].(map[string]any)
 for _,k:=range []string{"caption_top_inset","caption_bottom_inset"}{
  s,ok:=props[k].(schema)
  if !ok||s["minimum"]!=0||s["maximum"]!=timeline.MaxCaptionInset{t.Fatal(k,s)}
 }
}
