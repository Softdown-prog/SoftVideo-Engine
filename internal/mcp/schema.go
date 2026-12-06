package mcp

import (
 "reflect"
 "strings"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

type schema map[string]any

// Derive the structural schema from the same Go contract used by the REST API.
// Semantic constraints remain enforced by timeline.Validate on every call.
func schemaFor(t reflect.Type)schema{
 if s,ok:=detailSchema(t);ok{return s}
 if s,ok:=frameLayoutSchema(t);ok{return s}
 if s,ok:=backgroundSchema(t);ok{return s}
 if s,ok:=typographySchema(t);ok{return s}
 if s,ok:=motionBatchSchema(t);ok{return s}
 if s,ok:=audioProcessingSchema(t);ok{return s}
 switch t.Kind(){
 case reflect.Struct:
  props:=map[string]any{};required:=[]string{}
  for i:=0;i<t.NumField();i++{
   f:=t.Field(i);tag:=strings.Split(f.Tag.Get("json"),",")
   if tag[0]==""||tag[0]=="-"{continue}
   props[tag[0]]=schemaFor(f.Type)
   optional:=false
   for _,v:=range tag[1:]{if v=="omitempty"{optional=true}}
   if !optional{required=append(required,tag[0])}
  }
  s:=schema{"type":"object","properties":props,"additionalProperties":false}
  if len(required)>0{s["required"]=required}
  return s
 case reflect.Slice:return schema{"type":"array","items":schemaFor(t.Elem())}
 case reflect.Int,reflect.Int64:
  if t==reflect.TypeOf(timeline.CaptionFade(0)){return schema{"type":"integer","minimum":0,"maximum":2000}}
  if t==reflect.TypeOf(timeline.CaptionInset(0)){return schema{"type":"integer","minimum":0,"maximum":timeline.MaxCaptionInset,"description":"Caption inset in pixels; 0 keeps legacy five percent."}}
  if t==reflect.TypeOf(timeline.OverlayOpacity(0)){return schema{"type":"integer","minimum":0,"maximum":100,"description":"0 or omitted uses full opacity."}}
  if s,ok:=colorSchema(t);ok{return s}
  return schema{"type":"integer"}
 case reflect.String:
  if t==reflect.TypeOf(timeline.CaptionLayout("")){return schema{"type":"string","enum":timeline.CaptionLayouts()}}
  if t==reflect.TypeOf(timeline.AudioCurve("")){return schema{"type":"string","enum":timeline.AudioCurves(),"description":"Incoming audio gain curve; requires original audio mode and positive crossfade_ms."}}
  if t==reflect.TypeOf(timeline.TransitionKind("")){return schema{"type":"string","enum":timeline.TransitionKinds(),"description":"Incoming video transition; requires positive crossfade_ms. Empty uses legacy fade."}}
  if t==reflect.TypeOf(timeline.EncodingProfile("")){return schema{"type":"string","enum":timeline.EncodingProfiles()}}
  return schema{"type":"string"}
 default:panic("unsupported timeline schema type")
 }
}

type projectArgs struct{Project timeline.Project `json:"project"`}
type idArgs struct{ID string `json:"id"`}
type Tool struct{
 Name string `json:"name"`
 Description string `json:"description"`
 InputSchema schema `json:"inputSchema"`
}
func tools()[]Tool{
 project:=schemaFor(reflect.TypeOf(projectArgs{}))
 id:=schema{"type":"object","properties":map[string]any{"id":schema{"type":"string","pattern":"^[a-f0-9]{32}$"}},"required":[]string{"id"},"additionalProperties":false}
 return append([]Tool{
  subtitleTool(),
  {"health","Check local SoftVideo API availability.",schema{"type":"object","properties":map[string]any{},"additionalProperties":false}},
  {"get_layout_templates","List game promotion layout templates with editable project settings, title and CTA hints and advisory safe areas.",schema{"type":"object","properties":map[string]any{},"additionalProperties":false}},
  {"get_transition_presets","List suggested transition durations and audio gain curves. Copy fields into the incoming clip; validate frame alignment.",schema{"type":"object","properties":map[string]any{},"additionalProperties":false}},
  {"get_image_presets","List image presets. Copy the returned settings into a clip and adjust values before validating; no automatic effects.",schema{"type":"object","properties":map[string]any{},"additionalProperties":false}},
  {"validate_project","Validate a v1 timeline without rendering. Time units are milliseconds; see project documentation for semantic limits.",project},
  {"submit_render","Queue a render using imported media IDs and a validated v1 timeline.",project},
  {"get_render","Get render status and project by job ID.",id},
  {"cancel_render","Cancel a queued or running render by job ID.",id},
  {"get_media","Read metadata of previously imported media by ID.",id},
 },append(reviewTools(),agentTools()...)...)
}
