package mcp

func integerRange(lo,hi int)schema{return schema{"type":"integer","minimum":lo,"maximum":hi}}

func reviewTools()[]Tool{
 id:=schema{"type":"string","pattern":"^[a-f0-9]{32}$"}
 object:=func(props map[string]any,required ...string)schema{
  props["id"]=id
  return schema{"type":"object","properties":props,"required":append([]string{"id"},required...),"additionalProperties":false}
 }
 return []Tool{
  {"get_frame","Return a JPEG image from a completed render at the requested time in milliseconds.",object(map[string]any{"at_ms":integerRange(0,3600000),"max_edge":integerRange(64,640)},"at_ms")},
  {"get_sheet","Return a JPEG contact sheet in row-major order. Supply 2 to 12 strictly increasing timestamps in milliseconds.",object(map[string]any{"at_ms":schema{"type":"array","minItems":2,"maxItems":12,"items":integerRange(0,3600000)},"max_edge":integerRange(64,320),"columns":integerRange(1,4)},"at_ms")},
  {"get_image_metrics","Measure sampled render luminance, contrast and edge gradients. Use matching timestamps and dimensions for comparisons; no universal quality score.",object(map[string]any{"at_ms":schema{"type":"array","minItems":1,"maxItems":8,"items":integerRange(0,3600000)}},"at_ms")},
  {"get_quality","Detect possible black, frozen or silent intervals in the first 120 seconds of a completed render. Flags are not automatic judgments.",object(map[string]any{})},
 }
}
