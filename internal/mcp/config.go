package mcp

import (
 "errors"
 "net/url"
 "strings"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/auth"
)

// NewConfiguredClient accepts only operator-supplied origins, never tool arguments.
// Plain HTTP is restricted to the original loopback endpoint.
func NewConfiguredClient(base,token string)(*Client,error){
 if base==""{base=apiBase}
 if token!=""&&!auth.ValidToken(token){return nil,errors.New("invalid MCP token configuration")}
 if base!=apiBase{
  u,err:=url.Parse(base)
  if err!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.Opaque!=""||u.RawQuery!=""||u.ForceQuery||u.Fragment!=""||strings.Contains(base,"#")||(u.Path!=""&&u.Path!="/")||u.RawPath!=""||token==""{return nil,errors.New("remote API requires an HTTPS origin and token")}
  base=strings.TrimSuffix(base,"/")
 }
 c:=NewClient()
 c.base=base
 c.token=token
 return c,nil
}
