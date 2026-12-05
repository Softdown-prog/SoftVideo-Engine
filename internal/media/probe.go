package media

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "os/exec"
 "time"
)

type Prober interface {
 Probe(context.Context,string) (json.RawMessage,error)
}

type FFprobe struct {}

type limitedBuffer struct { bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int,error) {
 if len(p)> (1<<20)-b.Len() { return 0,errors.New("probe output limit exceeded") }
 return b.Buffer.Write(p)
}

func (FFprobe) Probe(ctx context.Context,path string) (json.RawMessage,error) {
 ctx,cancel:=context.WithTimeout(ctx,60*time.Second)
 defer cancel()
 // Only explicitly supported local container formats; no playlists, URLs or shell.
 cmd:=exec.CommandContext(ctx,"ffprobe","-v","error","-protocol_whitelist","file","-format_whitelist","mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,avi,wav,mp3,flac,ogg","-show_entries","format=format_name,duration:stream=index,codec_type,codec_name,width,height,r_frame_rate,duration,sample_rate,channels","-of","json","-i",path)
 var out limitedBuffer
 cmd.Stdout=&out
 if err:=cmd.Run();err!=nil {return nil,errors.New("ffprobe failed")}
 var p struct { Streams []struct { CodecType string `json:"codec_type"` } `json:"streams"` }
 if err:=json.Unmarshal(out.Bytes(),&p);err!=nil {return nil,errors.New("invalid probe output")}
 for _,s:=range p.Streams {if s.CodecType=="video"||s.CodecType=="audio" {return json.RawMessage(out.Bytes()),nil}}
 return nil,errors.New("no audio or video stream")
}
