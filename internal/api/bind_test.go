package api

import "testing"

func TestBindAddress(t *testing.T){
 for _,tc:=range []struct{value string;auth bool;want string}{
  {"",false,"127.0.0.1:8080"},{"127.0.0.1:8080",false,"127.0.0.1:8080"},
  {"0.0.0.0:8080",false,""},{"0.0.0.0:8080",true,"0.0.0.0:8080"},
  {":8080",true,""},{"0.0.0.0:80",true,""},{"[::]:8080",true,""},
 }{
  got,err:=BindAddress(tc.value,tc.auth)
  if got!=tc.want||(err==nil)!=(tc.want!=""){t.Fatalf("%q: got %q, %v",tc.value,got,err)}
 }
}
