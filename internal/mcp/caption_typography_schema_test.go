package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestTypographySchema(t *testing.T){
 props:=schemaFor(reflect.TypeOf(timeline.Project{}))["properties"].(map[string]any)
 for _,k:=range []string{"caption_font","caption_align","caption_box_mode"}{
  s,ok:=props[k].(schema);if !ok||s["enum"]==nil{t.Fatal(k,s)}
 }
 s,ok:=props["caption_stroke"].(schema);if !ok||s["maximum"]!=8{t.Fatal(s)}
 s,ok=props["caption_color"].(schema);if !ok||s["pattern"]==nil{t.Fatal(s)}
}
