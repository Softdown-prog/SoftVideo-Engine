package main

import (
 "log"
 "net/http"
 "os"
 "os/exec"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/api"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
)

func main() {
 if _,err:=exec.LookPath("ffprobe");err!=nil {log.Fatal("ffprobe required: ",err)}
 root:=os.Getenv("SOFTVIDEO_MEDIA_DIR");if root=="" {root="data/media"}
 store,err:=media.NewStore(root,2<<30,media.FFprobe{});if err!=nil {log.Fatal(err)}
 s:=&http.Server{Addr:"127.0.0.1:8080",Handler:api.New(store),ReadHeaderTimeout:5*time.Second,ReadTimeout:30*time.Minute,WriteTimeout:32*time.Minute,IdleTimeout:30*time.Second}
 log.Printf("SoftVideo Engine listening on %s",s.Addr)
 log.Fatal(s.ListenAndServe())
}
