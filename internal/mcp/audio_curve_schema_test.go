package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestAudioCurveSchema(t *testing.T){
 props:=schemaFor(reflect.TypeOf(timeline.Clip{}))["properties"].(map[string]any)
 s,ok:=props["audio_curve"].(schema)
 if !ok||!reflect.DeepEqual(s["enum"],timeline.AudioCurves()){t.Fatal(s)}
}
