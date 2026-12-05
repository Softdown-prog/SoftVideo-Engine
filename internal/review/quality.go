package review

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "math"
 "os/exec"
 "strconv"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
)

const maxScanMS int64 = 120000

type Interval struct {
 Kind string `json:"kind"`
 StartMS int64 `json:"start_ms"`
 EndMS int64 `json:"end_ms"`
 EndInferred bool `json:"end_inferred,omitempty"`
}

type QualityReport struct {
 ScannedMS int64 `json:"scanned_ms"`
 Partial bool `json:"partial"`
 HasAudio bool `json:"has_audio"`
 Intervals []Interval `json:"intervals"`
}

func durationMS(s string)int64{
 v,err:=strconv.ParseFloat(s,64)
 if err!=nil||math.IsNaN(v)||math.IsInf(v,0)||v<=0||v>86400{return 0}
 return int64(math.Round(v*1000))
}

// Quality scans a bounded prefix of a completed local render. Flags are
// observations for review, not automatic judgments about editing quality.
func(e *Extractor)Quality(ctx context.Context,path string)(QualityReport,error){
 select{case e.slot<-struct{}{}:defer func(){<-e.slot}();default:return QualityReport{},ErrBusy}
 ctx,cancel:=context.WithTimeout(ctx,90*time.Second);defer cancel()
 raw,err:=(media.FFprobe{}).Probe(ctx,path)
 if err!=nil{return QualityReport{},err}
 var info struct{
  Format struct{Duration string `json:"duration"`} `json:"format"`
  Streams []struct{Type string `json:"codec_type"`;Duration string `json:"duration"`} `json:"streams"`
 }
 if err=json.Unmarshal(raw,&info);err!=nil{return QualityReport{},err}
 duration:=durationMS(info.Format.Duration)
 var videoEnd,audioEnd int64
 video,audio:=false,false
 for _,s:=range info.Streams{
  if s.Type=="video"&&!video{video=true;videoEnd=durationMS(s.Duration)}
  if s.Type=="audio"&&!audio{audio=true;audioEnd=durationMS(s.Duration)}
 }
 if !video||duration==0{return QualityReport{},errors.New("video duration unavailable")}
 scanned:=min(duration,maxScanMS)
 if videoEnd==0{videoEnd=duration}
 if audioEnd==0{audioEnd=duration}
 args:=[]string{"-nostdin","-hide_banner","-nostats","-loglevel","info","-threads","1","-filter_threads","1","-protocol_whitelist","file","-format_whitelist","mov,mp4,m4a,3gp,3g2,mj2","-i",path,"-t",fmt.Sprintf("%.3f",float64(scanned)/1000),"-map","0:v:0","-vf","scale=320:320:force_original_aspect_ratio=decrease:force_divisible_by=2,blackdetect=d=0.5:pix_th=0.10:pic_th=0.98,freezedetect=n=-60dB:d=1"}
 if audio{args=append(args,"-map","0:a:0","-af","silencedetect=n=-50dB:d=0.5")}else{args=append(args,"-an")}
 args=append(args,"-sn","-dn","-f","null","-")
 cmd:=exec.CommandContext(ctx,"ffmpeg",args...)
 var logs boundedBuffer
 cmd.Stderr=&logs
 if err=cmd.Run();err!=nil{return QualityReport{},fmt.Errorf("quality analysis failed: %w",err)}
 report:=QualityReport{ScannedMS:scanned,Partial:duration>scanned,HasAudio:audio}
 report.Intervals=parseQuality(logs.String(),min(videoEnd,scanned),min(audioEnd,scanned),audio)
 return report,nil
}
