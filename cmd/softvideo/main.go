package main
import (
 "context"
 "errors"
 "log"
 "net/http"
 "os"
 "os/exec"
 "os/signal"
 "syscall"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/api"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/auth"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/jobs"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/render"
)
func main(){
 policy,err:=auth.NewPolicy(os.Getenv("SOFTVIDEO_API_TOKEN"),os.Getenv("SOFTVIDEO_READ_TOKEN"));if err!=nil{log.Fatal(err)}
 addr,err:=api.BindAddress(os.Getenv("SOFTVIDEO_BIND"),policy.Enabled());if err!=nil{log.Fatal(err)}
 for _,name:=range []string{"ffprobe","ffmpeg"}{if _,err:=exec.LookPath(name);err!=nil{log.Fatal(err)}}
 root:=os.Getenv("SOFTVIDEO_MEDIA_DIR");if root==""{root="data/media"}
 store,err:=media.NewStore(root,2<<30,media.FFprobe{});if err!=nil{log.Fatal(err)}
 jobRoot:=os.Getenv("SOFTVIDEO_JOBS_DIR");if jobRoot==""{jobRoot="data/jobs"}
 q,err:=jobs.New(jobRoot,render.Engine{Sources:store});if err!=nil{log.Fatal(err)}
 defer q.Close()
 handler:=api.NewWithJobs(store,q)
 if os.Getenv("SOFTVIDEO_DEPLOY_DRAIN")=="1" {
  if !policy.Enabled(){log.Fatal("deployment drain requires authentication")}
  handler=api.WithDeploymentDrain(handler,q)
 }
 s:=&http.Server{Addr:addr,Handler:api.WithAuth(handler,policy),ReadHeaderTimeout:5*time.Second,ReadTimeout:30*time.Minute,WriteTimeout:32*time.Minute,IdleTimeout:30*time.Second}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 go func(){<-ctx.Done();shutdown,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel();if s.Shutdown(shutdown)!=nil{_ = s.Close()}}()
 log.Printf("SoftVideo Engine listening on %s",s.Addr)
 if err=s.ListenAndServe();err!=nil&&!errors.Is(err,http.ErrServerClosed){log.Printf("server failed: %v",err);q.Close();os.Exit(1)}
}
