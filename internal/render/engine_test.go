package render
import (
 "context"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
type source string
func(s source)Source(string)(string,error){return string(s),nil}
func TestVerticalRender(t *testing.T){
 for _,bin:=range []string{"ffmpeg","ffprobe"}{if _,err:=exec.LookPath(bin);err!=nil{t.Fatal(err)}}
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.mp4")
 if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=blue:s=160x90:r=30:d=2","-c:v","mpeg4",input).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
 p:=timeline.Project{Version:1,Width:90,Height:160,FPS:30,Clips:[]timeline.Clip{{MediaID:"test",StartMS:0,DurationMS:500},{MediaID:"test",StartMS:1000,DurationMS:500}}}
 output:=filepath.Join(dir,"out.mp4")
 if err:=(Engine{Sources:source(input)}).Render(context.Background(),p,output);err!=nil{t.Fatal(err)}
 b,err:=exec.Command("ffprobe","-v","error","-select_streams","v:0","-show_entries","stream=width,height,codec_name,r_frame_rate","-of","default=nw=1",output).Output()
 if err!=nil{t.Fatal(err)}
 for _,want:=range []string{"width=90","height=160","codec_name=h264","r_frame_rate=30/1"}{if !strings.Contains(string(b),want){t.Fatalf("missing %s: %s",want,b)}}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 bad:=filepath.Join(dir,"cancelled.mp4")
 if err:=(Engine{Sources:source(input)}).Render(ctx,p,bad);err==nil{t.Fatal("cancel ignored")}
 if _,err=os.Stat(bad);!os.IsNotExist(err){t.Fatal("partial result published")}
}
