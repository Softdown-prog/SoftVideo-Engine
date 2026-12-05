package mcp

import (
 "reflect"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func typographySchema(t reflect.Type)(schema,bool){
 switch t{
 case reflect.TypeOf(timeline.CaptionFont("")):return schema{"type":"string","enum":timeline.CaptionFonts()},true
 case reflect.TypeOf(timeline.CaptionAlign("")):return schema{"type":"string","enum":timeline.CaptionAlignments()},true
 case reflect.TypeOf(timeline.CaptionBoxMode("")):return schema{"type":"string","enum":timeline.CaptionBoxModes()},true
 case reflect.TypeOf(timeline.CaptionColor("")):return schema{"type":"string","pattern":"^([0-9a-fA-F]{6})?$"},true
 case reflect.TypeOf(timeline.CaptionStroke(0)):return schema{"type":"integer","minimum":0,"maximum":8},true
 case reflect.TypeOf(timeline.CaptionShadow(0)):return schema{"type":"integer","minimum":-8,"maximum":8},true
 case reflect.TypeOf(timeline.CaptionBoxOpacity(0)):return schema{"type":"integer","minimum":0,"maximum":100,"description":"0 uses default 65 percent; use box mode none to remove background."},true
 case reflect.TypeOf(timeline.CaptionBoxPadding(0)):return schema{"type":"integer","minimum":0,"maximum":32},true
 default:return nil,false
 }
}
