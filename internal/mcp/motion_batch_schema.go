package mcp

import (
 "reflect"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func motionBatchSchema(t reflect.Type)(schema,bool){
 switch t{
 case reflect.TypeOf(timeline.PlaybackSpeed(0)):return schema{"type":"integer","anyOf":[]schema{{"enum":[]int{0}},{"minimum":50,"maximum":200}},"description":"Output playback speed percent; 0 is normal."},true
 case reflect.TypeOf(timeline.CropPercent(0)):return schema{"type":"integer","anyOf":[]schema{{"enum":[]int{0}},{"minimum":50,"maximum":100}}},true
 case reflect.TypeOf(timeline.CropOffset(0)):return schema{"type":"integer","minimum":-100,"maximum":100},true
 case reflect.TypeOf(timeline.MotionCurve("")):return schema{"type":"string","enum":timeline.MotionCurves()},true
 default:return nil,false
 }
}
