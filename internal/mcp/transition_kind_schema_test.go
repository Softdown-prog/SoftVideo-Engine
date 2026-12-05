package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestTransitionKindSchema(t *testing.T){
 props:=schemaFor(reflect.TypeOf(timeline.Clip{}))["properties"].(map[string]any)
 s,ok:=props["transition_kind"].(schema)
 if !ok||!reflect.DeepEqual(s["enum"],timeline.TransitionKinds()){t.Fatal(s)}
}
