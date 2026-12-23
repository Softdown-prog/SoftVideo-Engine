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
 logo,err:=e.overlaySource(p);if err!=nil{return err}
 output,err=filepath.Abs(output);if err!=nil{return err}
 dir,err:=os.MkdirTemp(filepath.Dir(output),".render-");if err!=nil{return err}
 defer os.RemoveAll(dir)
 var list strings.Builder
 for i,c:=range p.Clips{
  source,err:=e.Sources.Source(c.MediaID);if err!=nil{return err}
  source,err=filepath.Abs(source);if err!=nil{return err}
  name:=fmt.Sprintf("%06d.mp4",i)
  captionFile:=fmt.Sprintf("caption-%06d.txt",i)
  if c.Caption!=""{text,e:=p.CaptionText(c.Caption,c.CaptionPosition,c.CaptionSize);if e!=nil{return e};if err=os.WriteFile(filepath.Join(dir,captionFile),[]byte(text),0600);err!=nil{return err}}
  if err=writeTimedCaptions(dir,captionFile,p,c);err!=nil{return err}
  original:=false
  if p.AudioMode=="original"{original,err=hasAudio(ctx,source);if err!=nil{return fmt.Errorf("clip %d audio: %w",i,err)}}
  args:=clipArgs(p,c,source,filepath.Join(dir,name),captionFile,original)
  cmd:=exec.CommandContext(ctx,"ffmpeg",args...);cmd.Dir=dir
  if err=cmd.Run();err!=nil{return fmt.Errorf("clip %d: %w",i,err)}
  if c.HasSpeed(){if err=verifyFrames(ctx,filepath.Join(dir,name),c.DurationMS*int64(p.FPS)/1000);err!=nil{return fmt.Errorf("retimed clip %d: %w",i,err)}}
  fmt.Fprintf(&list,"file '%s'\n",name)
 }
 manifest:=filepath.Join(dir,"list.txt")
 if err=os.WriteFile(manifest,[]byte(list.String()),0600);err!=nil{return err}
 result:=filepath.Join(dir,"result.mp4")
 if p.HasCrossfade(){
  if err=renderCrossfade(ctx,p,dir,result);err!=nil{return err}
 }else if err=exec.CommandContext(ctx,"ffmpeg","-nostdin","-v","error","-f","concat","-safe","1","-protocol_whitelist","file","-i",manifest,"-c","copy","-movflags","+faststart",result).Run();err!=nil{return err}
 if p.HasAdvancedAudio(){
  mixed:=filepath.Join(dir,"advanced-audio.mp4")
  if err=e.mixAdvancedAudio(ctx,p,result,mixed);err!=nil{return fmt.Errorf("advanced audio: %w",err)}
  result=mixed
 }else if p.SoundtrackID!=""{
  mixed:=filepath.Join(dir,"mixed.mp4")
  if err=e.mixSoundtrack(ctx,p,result,mixed);err!=nil{return fmt.Errorf("soundtrack: %w",err)}
  result=mixed
 }
 if logo!=""{
  overlaid:=filepath.Join(dir,"overlaid.mp4")
  if err=renderOverlay(ctx,p,result,logo,overlaid);err!=nil{return fmt.Errorf("overlay: %w",err)}
  result=overlaid
 }
 marked:=filepath.Join(dir,"marked.mp4")
 if err=renderWatermark(ctx,p,result,marked);err!=nil{return err}
 if err=ctx.Err();err!=nil{return err}
 return os.Rename(marked,output)
}
