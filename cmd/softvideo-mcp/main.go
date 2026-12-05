package main

import (
 "context"
 "log"
 "os"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/mcp"
)

func main(){
 if err:=mcp.Serve(context.Background(),os.Stdin,os.Stdout,mcp.NewClient());err!=nil{log.Fatal(err)}
}
