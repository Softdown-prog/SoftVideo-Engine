package mcp

import (
 "bufio"
 "bytes"
 "context"
 "encoding/json"
 "io"
)

const ProtocolVersion="2025-06-18"
type request struct{
 JSONRPC string `json:"jsonrpc"`
 ID json.RawMessage `json:"id"`
 Method string `json:"method"`
 Params json.RawMessage `json:"params"`
}
type rpcError struct{Code int `json:"code"`;Message string `json:"message"`}
type response struct{
 JSONRPC string `json:"jsonrpc"`
 ID json.RawMessage `json:"id"`
 Result any `json:"result,omitempty"`
 Error *rpcError `json:"error,omitempty"`
}
func fail(id json.RawMessage,code int,message string)response{
 if len(id)==0{id=json.RawMessage("null")}
 return response{JSONRPC:"2.0",ID:id,Error:&rpcError{code,message}}
}
func success(id json.RawMessage,r any)response{return response{JSONRPC:"2.0",ID:id,Result:r}}

func validRequestID(id json.RawMessage)bool{
 if len(id)==0{return true}
 var v any
 d:=json.NewDecoder(bytes.NewReader(id));d.UseNumber()
 if d.Decode(&v)!=nil{return false}
 switch v.(type){case string,json.Number:return true}
 return false
}

// Serve implements the local newline-delimited JSON-RPC MCP lifecycle.
// No command execution or arbitrary URLs are accepted from the client.
func Serve(ctx context.Context,in io.Reader,out io.Writer,c *Client)error{
 scanner:=bufio.NewScanner(in);scanner.Buffer(make([]byte,4096),2<<20)
 enc:=json.NewEncoder(out)
 initialized,ready:=false,false
 for scanner.Scan(){
  if err:=ctx.Err();err!=nil{return err}
  line:=scanner.Bytes()
  var r request
  if !json.Valid(line){if err:=enc.Encode(fail(nil,-32700,"Parse error"));err!=nil{return err};continue}
  if json.Unmarshal(line,&r)!=nil||r.JSONRPC!="2.0"||r.Method==""||!validRequestID(r.ID){
   if err:=enc.Encode(fail(nil,-32600,"Invalid Request"));err!=nil{return err};continue
  }
  if len(r.ID)==0{
   if initialized&&r.Method=="notifications/initialized"{ready=true}
   continue
  }
  var reply response
  switch{
  case r.Method=="initialize":
   var p struct{ProtocolVersion string `json:"protocolVersion"`;Capabilities map[string]any `json:"capabilities"`;ClientInfo map[string]any `json:"clientInfo"`}
   if initialized||json.Unmarshal(r.Params,&p)!=nil||p.ProtocolVersion==""||p.Capabilities==nil||p.ClientInfo==nil{
    reply=fail(r.ID,-32602,"Invalid initialize parameters")
   }else{
    initialized=true
    reply=success(r.ID,map[string]any{"protocolVersion":ProtocolVersion,"capabilities":map[string]any{"tools":map[string]any{}},"serverInfo":map[string]string{"name":"softvideo-engine","version":"0.1.0"}})
   }
  case r.Method=="ping":reply=success(r.ID,map[string]any{})
  case !ready:reply=fail(r.ID,-32002,"Server not initialized")
  case r.Method=="tools/list":reply=success(r.ID,map[string]any{"tools":tools()})
  case r.Method=="tools/call":
   var p struct{Name string `json:"name"`;Arguments json.RawMessage `json:"arguments"`;Meta json.RawMessage `json:"_meta,omitempty"`}
   if decode(r.Params,&p)!=nil||p.Name==""{reply=fail(r.ID,-32602,"Invalid tool parameters");break}
   known:=false
   for _,t:=range tools(){if t.Name==p.Name{known=true;break}}
   if !known{reply=fail(r.ID,-32602,"Unknown tool");break}
   reply=success(r.ID,c.call(ctx,p.Name,p.Arguments))
  default:reply=fail(r.ID,-32601,"Method not found")
  }
  if err:=enc.Encode(reply);err!=nil{return err}
 }
 return scanner.Err()
}
