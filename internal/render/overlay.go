package render

import (
 "context"
 "fmt"
 "os/exec"
 "path/filepath"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

type pngSources interface{PNGSource(string)(string,error)}

func(e Engine) overlaySource(p timeline.Project)(string,error){
 if !p.HasOverlay(){return "",nil}
 sources,ok:=e.Sources.(pngSources)
 if !ok{return "",fmt.Errorf("source store does not support PNG overlays")}
 path,err:=sources.PNGSource(p.OverlayID);if err!=nil{return "",err}
 return filepath.Abs(path)
}

// Apply to the completed composition, so transitions never move the logo.
// Copy the existing audio stream and use the selected video encoding profile.
func renderOverlay(ctx context.Context,p timeline.Project,source,logo,output string)error{
 opacity:=int(p.OverlayOpacity);if opacity==0{opacity=100}
 graph:=fmt.Sprintf("[1:v:0]format=rgba,scale=%d:%d:force_original_aspect_ratio=decrease:force_divisible_by=2,format=rgba,colorchannelmixer=aa=%.2f[logo];[0:v:0][logo]overlay=x=%d:y=%d:eof_action=repeat:repeatlast=1:shortest=0:alpha=straight[video]",p.OverlayWidth,p.OverlayHeight,float64(opacity)/100,p.OverlayX,p.OverlayY)
 args:=[]string{"-nostdin","-v","error","-threads","2","-protocol_whitelist","file","-format_whitelist","mov,mp4,m4a,3gp,3g2,mj2","-i",source,"-threads","1","-protocol_whitelist","file","-f","image2","-pattern_type","none","-c:v","png","-i",logo,"-filter_complex_threads","2","-filter_complex",graph,"-map","[video]","-map","0:a:0?","-sn","-dn"}
 args=append(args,encoderArgs(p)...)
 args=append(args,"-c:a","copy","-movflags","+faststart",output)
 if err:=exec.CommandContext(ctx,"ffmpeg",args...).Run();err!=nil{return err}
 if p.HasCrossfade(){
  var total int64
  for _,c:=range p.Clips{total+=c.DurationMS-c.CrossfadeMS}
  return verifyFrames(ctx,output,total*int64(p.FPS)/1000)
 }
 return nil
}
