package mcp

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "time"
)

const apiBase="http://127.0.0.1:8080"

type Client struct{http *http.Client;base string}

func NewClient()*Client{
 return &Client{base:apiBase,http:&http.Client{
  Transport:&http.Transport{Proxy:nil,MaxIdleConns:2,MaxIdleConnsPerHost:2,IdleConnTimeout:30*time.Second},
  Timeout:10*time.Second,
  CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse},
 }}
}

func(c *Client)request(ctx context.Context,method,path string,body []byte)(string,error){
 req,err:=http.NewRequestWithContext(ctx,method,c.base+path,bytes.NewReader(body));if err!=nil{return "",err}
 if body!=nil{req.Header.Set("Content-Type","application/json")}
 res,err:=c.http.Do(req);if err!=nil{return "",errors.New("local API unavailable")}
 defer res.Body.Close()
 b,err:=io.ReadAll(io.LimitReader(res.Body,(2<<20)+1))
 if err!=nil||len(b)>2<<20||!json.Valid(b){return "",errors.New("invalid local API response")}
 if res.StatusCode<200||res.StatusCode>=300{return "",errors.New("API rejected request: "+res.Status)}
 return string(b),nil
}
