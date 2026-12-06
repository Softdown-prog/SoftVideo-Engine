package render

import (
 "context"
 "fmt"
 "os/exec"
 "path/filepath"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func(e Engine) advancedAudioArgs(ctx context.Context,p timeline.Project,source,output string)([]string,error){
 args:=[]string{"-nostdin","-v","error","-threads","2","-protocol_whitelist","file","-i",source}
 add:=func(id string,start int64)error{
  path,err:=e.Sources.Source(id);if err!=nil{return err}
  path,err=filepath.Abs(path);if err!=nil{return err}
  ok,err:=hasAudio(ctx,path);if err!=nil{return err};if !ok{return fmt.Errorf("audio asset has no audio stream")}
  args=append(args,"-threads","1","-protocol_whitelist","file","-format_whitelist","mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,avi,wav,mp3,flac,ogg","-ss",seconds(start),"-i",path)
  return nil
 }
 if p.SoundtrackID!=""{if err:=add(p.SoundtrackID,0);err!=nil{return nil,err}}
 for _,effect:=range p.SoundEffects{if err:=add(effect.MediaID,effect.StartMS);err!=nil{return nil,err}}
 return append(args,"-filter_complex_threads","2","-filter_complex",advancedAudioGraph(p),"-map","0:v:0","-map","[a]","-c:v","copy","-c:a","aac","-ar","48000","-ac","2","-b:a","128k","-movflags","+faststart",output),nil
}
func(e Engine) mixAdvancedAudio(ctx context.Context,p timeline.Project,source,output string)error{
 args,err:=e.advancedAudioArgs(ctx,p,source,output);if err!=nil{return err}
 if err=exec.CommandContext(ctx,"ffmpeg",args...).Run();err!=nil{return err}
 return verifyFrames(ctx,output,p.OutputDurationMS()*int64(p.FPS)/1000)
}
