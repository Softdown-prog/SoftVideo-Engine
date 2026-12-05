package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestEncodingProfileSchema(t *testing.T){
 s:=schemaFor(reflect.TypeOf(timeline.Project{}))
 props:=s["properties"].(map[string]any)
 field,ok:=props["encoding_profile"].(schema)
 if !ok||!reflect.DeepEqual(field["enum"],timeline.EncodingProfiles()){t.Fatal("encoding profile enum missing",field)}
}
