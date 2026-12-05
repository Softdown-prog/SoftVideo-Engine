package mcp

import (
 "bytes"
 "context"
 "encoding/base64"
 "encoding/json"
 "errors"
 "image/jpeg"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "time"
)

type frameArgs struct{
 ID string `json:"id"`
 AtMS *int64 `json:"at_ms"`
 MaxEdge *int `json:"max_edge,omitempty"`
}
type sheetArgs struct{
 ID string `json:"id"`
 AtMS []int64 `json:"at_ms"`
 MaxEdge *int `json:"max_edge,omitempty"`
 Columns *int `json:"columns,omitempty"`
}

func inRange(v *int,lo,hi int)bool{return v==nil||(*v>=lo&&*v<=hi)}
func validTime(v int64)bool{return v>=0&&v<=3600000}

func(c *Client)callReview(ctx context.Context,name string,raw json.RawMessage)ToolResult{
 invalid:=func()ToolResult{return result("",errors.New("invalid review arguments"))}
 switch name{
 case "get_quality":
  var a idArgs
  if decode(raw,&a)!=nil||!validID.MatchString(a.ID){return invalid()}
  data,_,err:=c.requestBytes(ctx,"GET","/v1/jobs/"+a.ID+"/quality",nil,100*time.Second)
  if err!=nil{return result("",err)}
  if !json.Valid(data){return result("",errors.New("invalid local API response"))}
  return result(string(data),nil)
 case "get_frame":
  var a frameArgs
  if decode(raw,&a)!=nil||!validID.MatchString(a.ID)||a.AtMS==nil||!validTime(*a.AtMS)||!inRange(a.MaxEdge,64,640){return invalid()}
  q:=url.Values{"at_ms":{strconv.FormatInt(*a.AtMS,10)}}
  if a.MaxEdge!=nil{q.Set("max_edge",strconv.Itoa(*a.MaxEdge))}
  return c.image(ctx,"/v1/jobs/"+a.ID+"/frame?"+q.Encode(),25*time.Second,"Requested frame at "+q.Get("at_ms")+" ms.")
 case "get_sheet":
  var a sheetArgs
  if decode(raw,&a)!=nil||!validID.MatchString(a.ID)||len(a.AtMS)<2||len(a.AtMS)>12||!inRange(a.MaxEdge,64,320)||!inRange(a.Columns,1,min(4,len(a.AtMS))){return invalid()}
  times:=make([]string,len(a.AtMS))
  for i,t:=range a.AtMS{if !validTime(t)||(i>0&&t<=a.AtMS[i-1]){return invalid()};times[i]=strconv.FormatInt(t,10)}
  columns:=min(3,len(times));if a.Columns!=nil{columns=*a.Columns}
  q:=url.Values{"at_ms":{strings.Join(times,",")},"columns":{strconv.Itoa(columns)}}
  if a.MaxEdge!=nil{q.Set("max_edge",strconv.Itoa(*a.MaxEdge))}
  return c.image(ctx,"/v1/jobs/"+a.ID+"/sheet?"+q.Encode(),65*time.Second,"Requested timestamps (ms), left to right then top to bottom: "+strings.Join(times,", ")+". Columns: "+strconv.Itoa(columns)+".")
 default:return invalid()
 }
}

func(c *Client)image(ctx context.Context,path string,timeout time.Duration,description string)ToolResult{
 data,header,err:=c.requestBytes(ctx,http.MethodGet,path,nil,timeout)
 if err!=nil{return result("",err)}
 cfg,err:=jpeg.DecodeConfig(bytes.NewReader(data))
 if err!=nil||header.Get("Content-Type")!="image/jpeg"||cfg.Width<=0||cfg.Height<=0||cfg.Width>3840||cfg.Height>3840||int64(cfg.Width)*int64(cfg.Height)>12*320*320{return result("",errors.New("invalid preview image"))}
 if _,err=jpeg.Decode(bytes.NewReader(data));err!=nil{return result("",errors.New("invalid preview image"))}
 return ToolResult{Content:[]Content{{Type:"text",Text:description},{Type:"image",Data:base64.StdEncoding.EncodeToString(data),MimeType:"image/jpeg"}}}
}
