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

type Client struct{http *http.Client;base string;token string}

func NewClient()*Client{
 return &Client{base:apiBase,http:&http.Client{
  Transport:&http.Transport{Proxy:nil,MaxIdleConns:2,MaxIdleConnsPerHost:2,IdleConnTimeout:30*time.Second},
  Timeout:100*time.Second,
  CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse},
 }}
}

func(c *Client)request(ctx context.Context,method,path string,body []byte)(string,error){
 b,_,err:=c.requestBytes(ctx,method,path,body,10*time.Second)
 if err!=nil{return "",err}
 if !json.Valid(b){return "",errors.New("invalid local API response")}
 return string(b),nil
}

func(c *Client)requestBytes(ctx context.Context,method,path string,body []byte,timeout time.Duration)([]byte,http.Header,error){
 ctx,cancel:=context.WithTimeout(ctx,timeout);defer cancel()
 req,err:=http.NewRequestWithContext(ctx,method,c.base+path,bytes.NewReader(body));if err!=nil{return nil,nil,err}
 if body!=nil{req.Header.Set("Content-Type","application/json")}
 if c.token!=""{req.Header.Set("Authorization","Bearer "+c.token)}
 res,err:=c.http.Do(req);if err!=nil{return nil,nil,errors.New("local API unavailable")}
 defer res.Body.Close()
 if res.StatusCode<200||res.StatusCode>=300{return nil,nil,errors.New("API rejected request: "+res.Status)}
 b,err:=io.ReadAll(io.LimitReader(res.Body,(2<<20)+1))
 if err!=nil||len(b)>2<<20{return nil,nil,errors.New("invalid local API response")}
 return b,res.Header,nil
}
