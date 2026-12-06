package render

import (
 "context"
 "encoding/json"
 "fmt"
 "os/exec"
 "path/filepath"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func hasAudio(ctx context.Context,path string)(bool,error){
 raw,err:=(media.FFprobe{}).Probe(ctx,path);if err!=nil{return false,err}
 var info struct{Streams []struct{Type string `json:"codec_type"`} `json:"streams"`}
 if err=json.Unmarshal(raw,&info);err!=nil{return false,err}
 for _,s:=range info.Streams{if s.Type=="audio"{return true,nil}}
 return false,nil
}

func gain(percent,defaultPercent int)string{
 if percent==0{percent=defaultPercent}
 return fmt.Sprintf("%.2f",float64(percent)/100)
}

// All intermediate clips use the same AAC layout. Silent clips receive an
// explicit silence stream so concatenation cannot drop later audio.
func clipAudio(p timeline.Project,c timeline.Clip,original bool)(inputs,outputs []string){
 if !p.HasAudio(){return nil,[]string{"-an"}}
 stream:="0:a:0"
 volume:=gain(p.OriginalVolume,100)
 if !original{
  inputs=[]string{"-f","lavfi","-i","anullsrc=r=48000:cl=stereo"}
  stream="1:a:0";volume="1.00"
 }
 prefix:="";if original{prefix=speedAudio(c)}
 processing:="";if original{processing=originalAudioFilters(p)}
 outputs=[]string{"-map",stream,"-af",prefix+"aresample=48000,"+processing+"volume="+volume+",apad"+fadeFilters(c,true),"-c:a","aac","-ar","48000","-ac","2","-b:a","128k","-shortest"}
 return
}

func (e Engine) mixSoundtrack(ctx context.Context,p timeline.Project,source,output string)error{
 path,err:=e.Sources.Source(p.SoundtrackID);if err!=nil{return err}
 path,err=filepath.Abs(path);if err!=nil{return err}
 ok,err:=hasAudio(ctx,path);if err!=nil{return err};if !ok{return fmt.Errorf("soundtrack has no audio stream")}
 filter:="[0:a:0]aresample=48000,aformat=channel_layouts=stereo[base];[1:a:0]aresample=48000,aformat=channel_layouts=stereo,volume="+gain(p.SoundtrackVolume,25)+"[music];[base][music]amix=inputs=2:duration=first:normalize=0,alimiter=limit=0.95:level=0:latency=1[a]"
 args:=[]string{"-nostdin","-v","error","-threads","2","-protocol_whitelist","file","-i",source,"-threads","2","-protocol_whitelist","file","-format_whitelist","mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,avi,wav,mp3,flac,ogg","-i",path,"-filter_complex_threads","2","-filter_complex",filter,"-map","0:v:0","-map","[a]","-c:v","copy","-c:a","aac","-ar","48000","-ac","2","-b:a","128k","-movflags","+faststart",output}
 return exec.CommandContext(ctx,"ffmpeg",args...).Run()
}
