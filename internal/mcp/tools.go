package mcp

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "io"
 "regexp"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

var validID=regexp.MustCompile("^[a-f0-9]{32}$")

func decode(raw json.RawMessage,dst any)error{
 if len(raw)==0{raw=[]byte("{}")}
 if len(bytes.TrimSpace(raw))==0||bytes.TrimSpace(raw)[0]!='{'{return errors.New("expected JSON object")}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if err:=d.Decode(dst);err!=nil{return errors.New("invalid arguments")}
 if d.Decode(new(any))!=io.EOF{return errors.New("invalid arguments")}
 return nil
}

type ToolResult struct{
 Content []Content `json:"content"`
 IsError bool `json:"isError,omitempty"`
}
type Content struct{
 Type string `json:"type"`
 Text string `json:"text,omitempty"`
 Data string `json:"data,omitempty"`
 MimeType string `json:"mimeType,omitempty"`
}
func result(text string,err error)ToolResult{
 if err!=nil{return ToolResult{Content:[]Content{{Type:"text",Text:err.Error()}},IsError:true}}
 return ToolResult{Content:[]Content{{Type:"text",Text:text}}}
}
func(c *Client)call(ctx context.Context,name string,raw json.RawMessage)ToolResult{
 bad:=func(err error)ToolResult{return result("",err)}
 switch name{
 case "get_capabilities","get_export_presets","compare_renders":return c.callAgentTool(ctx,name,raw)
 case "parse_subtitles":return c.callSubtitles(ctx,raw)
 case "health":
  if err:=decode(raw,&struct{}{});err!=nil{return bad(err)}
  s,e:=c.request(ctx,"GET","/health",nil);return result(s,e)
 case "get_layout_templates":
  if err:=decode(raw,&struct{}{});err!=nil{return bad(err)}
  s,e:=c.request(ctx,"GET","/v1/presets/layout",nil);return result(s,e)
 case "get_transition_presets":
  if err:=decode(raw,&struct{}{});err!=nil{return bad(err)}
  s,e:=c.request(ctx,"GET","/v1/presets/transition",nil);return result(s,e)
 case "get_image_presets":
  if err:=decode(raw,&struct{}{});err!=nil{return bad(err)}
  s,e:=c.request(ctx,"GET","/v1/presets/image",nil);return result(s,e)
 case "validate_project","submit_render":
  var a projectArgs
  if err:=decode(raw,&a);err!=nil{return bad(err)}
  if err:=timeline.Validate(a.Project);err!=nil{return bad(err)}
  b,e:=json.Marshal(a.Project);if e!=nil{return bad(e)}
  path:="/v1/projects/validate";if name=="submit_render"{path="/v1/jobs"}
  s,e:=c.request(ctx,"POST",path,b);return result(s,e)
 case "get_render","cancel_render","get_media":
  var a idArgs
  if err:=decode(raw,&a);err!=nil{return bad(err)}
  if !validID.MatchString(a.ID){return bad(errors.New("invalid ID"))}
  method,path:="GET","/v1/jobs/"+a.ID
  if name=="cancel_render"{method="POST";path+="/cancel"}
  if name=="get_media"{path="/v1/media/"+a.ID}
  s,e:=c.request(ctx,method,path,nil);return result(s,e)
 case "get_image_metrics":return c.callImageMetrics(ctx,raw)
 case "get_frame","get_sheet","get_quality":return c.callReview(ctx,name,raw)
 default:return bad(errors.New("unknown tool"))
 }
}
