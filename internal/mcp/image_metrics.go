package mcp

import (
 "context"
 "encoding/json"
 "errors"
 "strconv"
 "strings"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/review"
)

type metricArgs struct{
 ID string `json:"id"`
 AtMS []*int64 `json:"at_ms"`
}

func(c *Client)callImageMetrics(ctx context.Context,raw json.RawMessage)ToolResult{
 invalid:=func()ToolResult{return result("",errors.New("invalid image metrics arguments"))}
 var a metricArgs
 if decode(raw,&a)!=nil||!validID.MatchString(a.ID)||len(a.AtMS)<1||len(a.AtMS)>review.MaxMetricSamples{return invalid()}
 times:=make([]int64,len(a.AtMS))
 for i,p:=range a.AtMS{if p==nil{return invalid()};times[i]=*p}
 if !review.ValidMetricTimes(times){return invalid()}
 parts:=make([]string,len(times))
 for i,t:=range times{parts[i]=strconv.FormatInt(t,10)}
 // Commas are allowed in URL query values; generated numbers are validated.
 query:="at_ms="+strings.Join(parts,",")
 path:="/v1/jobs/"+a.ID+"/image-metrics?"+query
 data,_,err:=c.requestBytes(ctx,"GET",path,nil,65*time.Second)
 if err!=nil{return result("",err)}
 if !json.Valid(data){return result("",errors.New("invalid local API response"))}
 return result(string(data),nil)
}
