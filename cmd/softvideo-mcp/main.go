package main

import (
 "context"
 "log"
 "os"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/mcp"
)

func main(){
 client,err:=mcp.NewConfiguredClient(os.Getenv("SOFTVIDEO_API_BASE_URL"),os.Getenv("SOFTVIDEO_MCP_TOKEN"));if err!=nil{log.Fatal(err)}
 if err=mcp.Serve(context.Background(),os.Stdin,os.Stdout,client);err!=nil{log.Fatal(err)}
}
