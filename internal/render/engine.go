package render

import (
 "context"
 "errors"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

type Sources interface {Source(string)(string,error)}
type Engine struct { Sources Sources }

func (e Engine) Render(ctx context.Context,p timeline.Project,output string) error {
 if err:=timeline.Validate(p);err!=nil{return err}
 if e.Sources==nil{return errors.New("missing media store")}
 ctx,cancel:=context.WithTimeout(ctx,2*time.Hour);defer cancel()
 dir,err:=os.MkdirTemp(filepath.Dir(output),".render-");if err!=nil{return err}
 defer os.RemoveAll(dir)
 var list strings.Builder
 for i,c:=range p.Clips{
  source,err:=e.Sources.Source(c.MediaID);if err!=nil{return err}
  name:=fmt.Sprintf("%06d.mp4",i)
  args:=clipArgs(p,c,source,filepath.Join(dir,name))
  if err=exec.CommandContext(ctx,"ffmpeg",args...).Run();err!=nil{return fmt.Errorf("clip %d: %w",i,err)}
  fmt.Fprintf(&list,"file '%s'\n",name)
 }
 manifest:=filepath.Join(dir,"list.txt")
 if err=os.WriteFile(manifest,[]byte(list.String()),0600);err!=nil{return err}
 result:=filepath.Join(dir,"result.mp4")
 if err=exec.CommandContext(ctx,"ffmpeg","-nostdin","-v","error","-f","concat","-safe","1","-protocol_whitelist","file","-i",manifest,"-c","copy","-movflags","+faststart",result).Run();err!=nil{return err}
 if err=ctx.Err();err!=nil{return err}
 return os.Rename(result,output)
}
