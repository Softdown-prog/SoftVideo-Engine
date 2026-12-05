package mcp

import (
 "reflect"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func frameLayoutSchema(t reflect.Type)(schema,bool){
 switch t{
 case reflect.TypeOf(timeline.FrameMargin(0)):
  return schema{"type":"integer","minimum":0,"maximum":timeline.MaxFrameMargin,"multipleOf":2},true
 case reflect.TypeOf(timeline.FrameBorder(0)):
  return schema{"type":"integer","minimum":0,"maximum":timeline.MaxFrameBorder,"multipleOf":2},true
 case reflect.TypeOf(timeline.FrameAlignX("")):
  return schema{"type":"string","enum":timeline.FrameAlignXValues()},true
 case reflect.TypeOf(timeline.FrameAlignY("")):
  return schema{"type":"string","enum":timeline.FrameAlignYValues()},true
 default:return nil,false
 }
}
