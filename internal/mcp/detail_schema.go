package mcp

import (
 "reflect"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func detailSchema(t reflect.Type)(schema,bool){
 switch t{
 case reflect.TypeOf(timeline.Sharpness(0)),reflect.TypeOf(timeline.Denoise(0)):
  return schema{"type":"integer","minimum":timeline.DetailMin,"maximum":timeline.DetailMax,"default":0},true
 case reflect.TypeOf(timeline.ScaleMode("")):
  return schema{"type":"string","enum":timeline.ScaleModes(),"default":""},true
 default:return nil,false
 }
}
