package api

import "errors"

// BindAddress preserves the default loopback listener. Container networking
// requires an explicit all-interface listener and enabled authentication.
func BindAddress(value string,authenticated bool)(string,error){
 switch value{
 case "", "127.0.0.1:8080":return "127.0.0.1:8080",nil
 case "0.0.0.0:8080":
  if authenticated{return value,nil}
  return "",errors.New("non-loopback listener requires authentication")
 default:return "",errors.New("unsupported listener address")
 }
}
