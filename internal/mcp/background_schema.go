package mcp

import (
 "reflect"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func backgroundSchema(t reflect.Type)(schema,bool){
 switch t{
 case reflect.TypeOf(timeline.BackgroundMode("")):
  return schema{"type":"string","enum":timeline.BackgroundModes()},true
 case reflect.TypeOf(timeline.BackgroundBlur(0)):
  return schema{"type":"integer","minimum":0,"maximum":timeline.MaxBackgroundBlur,"description":"Zero uses default sigma 12 in blur mode."},true
 default:return nil,false
 }
}
