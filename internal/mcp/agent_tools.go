package mcp

import (
 "context"
 "encoding/json"
 "errors"
 "net/url"
 "strconv"
 "strings"
 "time"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/review"
)
func agentTools()[]Tool{
 empty:=schema{"type":"object","properties":map[string]any{},"additionalProperties":false}
 id:=schema{"type":"string","pattern":"^[a-f0-9]{32}$"}
 return []Tool{
  {"get_capabilities","Discover API features, active services, limits and a sample project. Validate the complete timeline before submitting.",empty},
  {"get_export_presets","List six 30 FPS MP4 output presets in vertical, landscape and square formats.",empty},
  {"compare_renders","Compare two completed renders visually at identical times. Left before, right after; same dimensions, FPS and nominal duration required. Ensure the scenes match.",schema{"type":"object","properties":map[string]any{"id":id,"other_id":id,"at_ms":schema{"type":"array","minItems":1,"maxItems":review.MaxComparisonSamples,"items":integerRange(0,3600000)},"max_edge":integerRange(64,320)},"required":[]string{"id","other_id","at_ms"},"additionalProperties":false}},
 }
}
func(c *Client)callAgentTool(ctx context.Context,name string,raw json.RawMessage)ToolResult{
 invalid:=func()ToolResult{return result("",errors.New("invalid agent tool arguments"))}
 switch name{
 case "get_capabilities","get_export_presets":
  if decode(raw,&struct{}{})!=nil{return invalid()}
  path:="/v1/capabilities";if name=="get_export_presets"{path="/v1/presets/export"}
  s,e:=c.request(ctx,"GET",path,nil);return result(s,e)
 case "compare_renders":
  var a struct{ID string `json:"id"`;OtherID string `json:"other_id"`;AtMS []*int64 `json:"at_ms"`;MaxEdge *int `json:"max_edge,omitempty"`}
  if decode(raw,&a)!=nil||!validID.MatchString(a.ID)||!validID.MatchString(a.OtherID)||a.ID==a.OtherID||len(a.AtMS)<1||len(a.AtMS)>review.MaxComparisonSamples||!inRange(a.MaxEdge,64,320){return invalid()}
  times:=make([]int64,len(a.AtMS));parts:=make([]string,len(a.AtMS))
  for i,v:=range a.AtMS{if v==nil{return invalid()};times[i]=*v;parts[i]=strconv.FormatInt(*v,10)}
  if !review.ValidComparisonTimes(times){return invalid()}
  q:=url.Values{"other_id":{a.OtherID},"at_ms":{strings.Join(parts,",")}}
  if a.MaxEdge!=nil{q.Set("max_edge",strconv.Itoa(*a.MaxEdge))}
  return c.image(ctx,"/v1/jobs/"+a.ID+"/compare?"+q.Encode(),65*time.Second,"Before (left), after (right); rows at "+strings.Join(parts,", ")+" ms. Visual comparison only; matching scenes must be confirmed.")
 default:return invalid()
 }
}
