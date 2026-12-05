package review

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
)

const maxPreviewBytes int64 = 8<<20

func videoDuration(ctx context.Context,path string)(int64,error){
 raw,err:=(media.FFprobe{}).Probe(ctx,path);if err!=nil{return 0,err}
 var info struct{
  Format struct{Duration string `json:"duration"`} `json:"format"`
  Streams []struct{Type string `json:"codec_type"`;Duration string `json:"duration"`} `json:"streams"`
 }
 if err=json.Unmarshal(raw,&info);err!=nil{return 0,err}
 for _,s:=range info.Streams{
  if s.Type=="video"{
   d:=durationMS(s.Duration);if d==0{d=durationMS(info.Format.Duration)}
   if d>0{return d,nil}
  }
 }
 return 0,ErrNoFrame
}

// Preview produces a bounded, disposable MP4 from a trusted completed render.
func(e *Extractor)Preview(ctx context.Context,path string,atMS,lengthMS int64,edge int)([]byte,error){
 if atMS<0||atMS>3600000||lengthMS<250||lengthMS>30000||edge<128||edge>480||edge%2!=0{return nil,ErrInvalid}
 select{case e.slot<-struct{}{}:defer func(){<-e.slot}();default:return nil,ErrBusy}
 ctx,cancel:=context.WithTimeout(ctx,60*time.Second);defer cancel()
 duration,err:=videoDuration(ctx,path);if err!=nil{return nil,err}
 if atMS>=duration{return nil,ErrNoFrame}
 lengthMS=min(lengthMS,duration-atMS)
 dir,err:=os.MkdirTemp("","softvideo-preview-");if err!=nil{return nil,err}
 defer os.RemoveAll(dir)
 output:=filepath.Join(dir,"preview.mp4")
 filter:=fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease:force_divisible_by=2,setsar=1,fps=15",edge,edge)
 args:=[]string{"-nostdin","-v","error","-threads","1","-filter_threads","1","-protocol_whitelist","file","-format_whitelist","mov,mp4,m4a,3gp,3g2,mj2","-ss",fmt.Sprintf("%.3f",float64(atMS)/1000),"-i",path,"-t",fmt.Sprintf("%.3f",float64(lengthMS)/1000),"-map","0:v:0","-map","0:a:0?","-sn","-dn","-vf",filter,"-c:v","libx264","-threads","1","-preset","veryfast","-crf","30","-maxrate","700k","-bufsize","1400k","-pix_fmt","yuv420p","-c:a","aac","-b:a","64k","-ac","2","-ar","48000","-fs","8388608","-movflags","+faststart",output}
 if err=exec.CommandContext(ctx,"ffmpeg",args...).Run();err!=nil{return nil,fmt.Errorf("preview encoding failed: %w",err)}
 stat,err:=os.Stat(output);if err!=nil{return nil,err}
 if stat.Size()>=maxPreviewBytes{return nil,errors.New("preview exceeds size limit")}
 actual,err:=videoDuration(ctx,output);if err!=nil{return nil,err}
 // Permit frame-rate quantization, not an unexpectedly truncated preview.
 if actual+150<lengthMS||actual>lengthMS+150{return nil,errors.New("preview duration mismatch")}
 if err=ctx.Err();err!=nil{return nil,err}
 return os.ReadFile(output)
}
