package api

import (
 "net/http"
 "strings"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/auth"
)

// WithAuth protects every route when a policy is configured.
// It also denies browser-originated calls: the API is an agent service, not a web UI.
func WithAuth(next http.Handler,p auth.Policy)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  if len(r.Header.Values("Origin"))!=0{
   reply(w,403,map[string]string{"error":"browser origins are not supported"});return
  }
  if !p.Enabled(){next.ServeHTTP(w,r);return}
  values:=r.Header.Values("Authorization")
  role:=""
  if len(values)==1{
   scheme,token,ok:=strings.Cut(values[0]," ")
   if ok&&strings.EqualFold(scheme,"Bearer"){role=p.Role(token)}
  }
  if role==""{
   w.Header().Set("WWW-Authenticate","Bearer")
   reply(w,401,map[string]string{"error":"authentication required"});return
  }
  if role=="read"&&r.Method!="GET"&&r.Method!="HEAD"{
   reply(w,403,map[string]string{"error":"insufficient permissions"});return
  }
  next.ServeHTTP(w,r)
 })
}
