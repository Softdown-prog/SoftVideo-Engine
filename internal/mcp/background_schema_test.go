package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestBackgroundSchema(t *testing.T){
 props:=schemaFor(reflect.TypeOf(timeline.Project{}))["properties"].(map[string]any)
 mode,ok:=props["background_mode"].(schema)
 if !ok||!reflect.DeepEqual(mode["enum"],timeline.BackgroundModes()){t.Fatal(mode)}
 strength,ok:=props["background_blur"].(schema)
 if !ok||strength["maximum"]!=20{t.Fatal(strength)}
}
