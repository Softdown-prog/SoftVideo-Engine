package mcp

import (
 "reflect"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func audioProcessingSchema(t reflect.Type)(schema,bool){
 switch t{
 case reflect.TypeOf(timeline.EQGain(0)):return schema{"type":"integer","minimum":-12,"maximum":12},true
 case reflect.TypeOf(timeline.NoiseReduction(0)):return schema{"type":"integer","anyOf":[]schema{{"enum":[]int{0}},{"minimum":6,"maximum":24}}},true
 case reflect.TypeOf(timeline.LoudnessTarget(0)):return schema{"type":"integer","anyOf":[]schema{{"enum":[]int{0}},{"minimum":-24,"maximum":-14}}},true
 case reflect.TypeOf(timeline.DuckingStrength(0)):return schema{"type":"integer","minimum":0,"maximum":100},true
 case reflect.TypeOf(timeline.EffectVolume(0)):return schema{"type":"integer","minimum":0,"maximum":200},true
 case reflect.TypeOf(timeline.EffectFade(0)):return schema{"type":"integer","minimum":0,"maximum":2000},true
 case reflect.TypeOf([]timeline.SoundEffect{}):return schema{"type":"array","maxItems":timeline.MaxSoundEffects,"items":schemaFor(reflect.TypeOf(timeline.SoundEffect{}))},true
 default:return nil,false
 }
}
