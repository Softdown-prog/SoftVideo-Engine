package mcp

import (
 "reflect"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func colorSchema(t reflect.Type)(schema,bool){
 var lo,hi int
 switch t{
 case reflect.TypeOf(timeline.Brightness(0)):lo,hi=timeline.BrightnessMin,timeline.BrightnessMax
 case reflect.TypeOf(timeline.Contrast(0)):lo,hi=timeline.ContrastMin,timeline.ContrastMax
 case reflect.TypeOf(timeline.Saturation(0)):lo,hi=timeline.SaturationMin,timeline.SaturationMax
 case reflect.TypeOf(timeline.Gamma(0)):lo,hi=timeline.GammaMin,timeline.GammaMax
 default:return nil,false
 }
 return schema{"type":"integer","minimum":lo,"maximum":hi,"default":0,"description":"Signed adjustment in percentage points; zero is neutral."},true
}
