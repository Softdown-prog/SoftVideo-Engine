package review

import (
 "bytes"
 "context"
 "errors"
 "fmt"
 "image/jpeg"
 "os/exec"
 "time"
)

var (
 ErrBusy=errors.New("another preview is in progress")
 ErrInvalid=errors.New("invalid preview parameters")
 ErrNoFrame=errors.New("no frame at requested position")
)

type Extractor struct {slot chan struct{}}
func New()*Extractor{return &Extractor{slot:make(chan struct{},1)}}

type boundedBuffer struct{bytes.Buffer}
func(b *boundedBuffer)Write(p []byte)(int,error){
 if len(p)>(2<<20)-b.Len(){return 0,errors.New("preview exceeds size limit")}
 return b.Buffer.Write(p)
}

// Frame reads only a trusted local render path supplied by the server.
func(e *Extractor)Frame(ctx context.Context,path string,atMS int64,maxEdge int)([]byte,error){
 if atMS<0||atMS>3600000||maxEdge<64||maxEdge>640{return nil,ErrInvalid}
 select{case e.slot<-struct{}{}:defer func(){<-e.slot}();default:return nil,ErrBusy}
 return extractFrame(ctx,path,atMS,maxEdge)
}

// extractFrame assumes the caller holds the shared review slot.
func extractFrame(ctx context.Context,path string,atMS int64,maxEdge int)([]byte,error){
 ctx,cancel:=context.WithTimeout(ctx,20*time.Second);defer cancel()
 filter:=fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease:force_divisible_by=2,setsar=1",maxEdge,maxEdge)
 cmd:=exec.CommandContext(ctx,"ffmpeg","-nostdin","-v","error","-threads","1","-filter_threads","1","-protocol_whitelist","file","-format_whitelist","mov,mp4,m4a,3gp,3g2,mj2","-ss",fmt.Sprintf("%.3f",float64(atMS)/1000),"-i",path,"-map","0:v:0","-an","-sn","-dn","-frames:v","1","-vf",filter,"-c:v","mjpeg","-threads","1","-q:v","3","-f","image2pipe","pipe:1")
 var out boundedBuffer
 cmd.Stdout=&out
 if err:=cmd.Run();err!=nil{return nil,fmt.Errorf("preview extraction failed: %w",err)}
 if out.Len()==0{return nil,ErrNoFrame}
 cfg,err:=jpeg.DecodeConfig(bytes.NewReader(out.Bytes()))
 if err!=nil||cfg.Width>maxEdge||cfg.Height>maxEdge{return nil,errors.New("invalid generated preview")}
 return out.Bytes(),nil
}
