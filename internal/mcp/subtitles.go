package mcp

import (
 "context"
 "encoding/json"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/subtitles"
)
func subtitleTool()Tool{
 return Tool{"parse_subtitles","Convert bounded plain SRT or WebVTT text into clip-local captions; does not read files or submit a job.",schema{"type":"object","properties":map[string]any{"format":schema{"type":"string","enum":[]string{"srt","vtt"}},"text":schema{"type":"string","maxLength":subtitles.MaxBytes}},"required":[]string{"format","text"},"additionalProperties":false}}
}
func(c *Client)callSubtitles(ctx context.Context,raw json.RawMessage)ToolResult{
 var a struct{Format string `json:"format"`;Text string `json:"text"`}
 if err:=decode(raw,&a);err!=nil{return result("",err)}
 if _,err:=subtitles.Parse(a.Format,a.Text);err!=nil{return result("",err)}
 b,err:=json.Marshal(a);if err!=nil{return result("",err)}
 s,err:=c.request(ctx,"POST","/v1/subtitles/parse",b)
 return result(s,err)
}
