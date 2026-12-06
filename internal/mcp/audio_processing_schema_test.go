package mcp

import (
 "reflect"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestAdvancedAudioSchema(t *testing.T){
 props:=schemaFor(reflect.TypeOf(timeline.Project{}))["properties"].(map[string]any)
 for _,k:=range []string{"eq_bass","eq_mid","eq_treble","audio_denoise","loudness_lufs","ducking","sound_effects"}{if props[k]==nil{t.Fatal(k)}}
 if props["sound_effects"].(schema)["maxItems"]!=timeline.MaxSoundEffects{t.Fatal(props)}
}
