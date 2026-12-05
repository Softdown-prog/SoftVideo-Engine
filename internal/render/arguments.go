package render
import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func clipArgs(p timeline.Project,c timeline.Clip,source,output,captionFile string,original bool)[]string{
 filter:=videoFilter(p,c,captionFile)+fadeFilters(c,false)
 inputs,audio:=clipAudio(p,c,original)
 args:=[]string{"-nostdin","-v","error","-threads","2","-filter_threads","2","-protocol_whitelist","file","-format_whitelist","mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,avi","-ss",fmt.Sprintf("%.3f",float64(c.StartMS)/1000),"-i",source}
 args=append(args,inputs...)
 args=append(args,"-t",fmt.Sprintf("%.3f",float64(c.DurationMS)/1000))
 if p.HasDynamicBackground(){
  args=append(args,"-filter_complex_threads","2","-filter_complex",backgroundGraph(p,c,captionFile),"-map","[video]","-sn","-dn")
 }else{
  args=append(args,"-map","0:v:0","-sn","-dn","-vf",filter)
 }
 args=append(args,encoderArgs(p)...)
 args=append(args,audio...)
 return append(args,"-f","mp4",output)
}
