package main

import (
 "io"
 "net/http"
 "os"
 "time"
)

func main(){
 c:=&http.Client{Timeout:3*time.Second,Transport:&http.Transport{Proxy:nil},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 req,err:=http.NewRequest("GET","http://127.0.0.1:8080/health",nil)
 if err!=nil{os.Exit(1)}
 if token:=os.Getenv("SOFTVIDEO_API_TOKEN");token!=""{req.Header.Set("Authorization","Bearer "+token)}
 res,err:=c.Do(req);if err!=nil{os.Exit(1)}
 _,_=io.Copy(io.Discard,io.LimitReader(res.Body,4096))
 _=res.Body.Close()
 if res.StatusCode!=http.StatusOK{os.Exit(1)}
}
