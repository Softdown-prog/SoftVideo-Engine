package main
import (
 "context"
 "encoding/json"
 "io"
 "log"
 "os"
 "os/signal"
 "syscall"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/render"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func main(){
 if len(os.Args)!=3{log.Fatal("usage: softvideo-render project.json output.mp4")}
 root:=os.Getenv("SOFTVIDEO_MEDIA_DIR");if root==""{root="data/media"}
 store,err:=media.NewStore(root,2<<30,media.FFprobe{});if err!=nil{log.Fatal(err)}
 f,err:=os.Open(os.Args[1]);if err!=nil{log.Fatal(err)};defer f.Close()
 d:=json.NewDecoder(io.LimitReader(f,1<<20));d.DisallowUnknownFields()
 var p timeline.Project
 if err=d.Decode(&p);err!=nil{log.Fatal(err)}
 if err=d.Decode(new(any));err!=io.EOF{log.Fatal("expected one JSON object")}
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer cancel()
 if err=(render.Engine{Sources:store}).Render(ctx,p,os.Args[2]);err!=nil{log.Fatal(err)}
}
