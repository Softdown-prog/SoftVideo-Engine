package render
import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func clipArgs(p timeline.Project,c timeline.Clip,source,output,captionFile string)[]string{
 filter:=videoFilter(p,c,captionFile)
 return []string{"-nostdin","-v","error","-threads","2","-filter_threads","2","-protocol_whitelist","file","-format_whitelist","mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,avi","-ss",fmt.Sprintf("%.3f",float64(c.StartMS)/1000),"-i",source,"-t",fmt.Sprintf("%.3f",float64(c.DurationMS)/1000),"-map","0:v:0","-an","-sn","-dn","-vf",filter,"-c:v","libx264","-threads","2","-preset","veryfast","-crf","23","-pix_fmt","yuv420p","-f","mp4",output}
}
