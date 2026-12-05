package render

import (
 "bytes"
 "context"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestStyleFilter(t *testing.T){
 p:=timeline.Project{Width:1080,Height:1920,FPS:30,Background:"102030",Margin:24}
 c:=timeline.Clip{Caption:"%{evil}: 'text'",CaptionPosition:"top",CaptionSize:48}
 f:=videoFilter(p,c,"caption-000000.txt")
 for _,want:=range []string{"scale=1032:1872","pad=1080:1920","0x102030","textfile=caption-000000.txt","expansion=none","fontsize=48","y=h*0.05"}{if !strings.Contains(f,want){t.Fatal(f)}}
 if strings.Contains(f,c.Caption){t.Fatal("raw text in filter")}
}

func TestStyledRender(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.mp4")
 if b,e:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=blue:s=160x90:r=30:d=1","-c:v","mpeg4",input).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 p:=timeline.Project{Version:1,Width:180,Height:320,FPS:30,Background:"204060",Margin:12,Clips:[]timeline.Clip{{MediaID:"x",DurationMS:500,Caption:"100%: ação",CaptionPosition:"top",CaptionSize:16}}}
 styled:=filepath.Join(dir,"styled.mp4")
 e:=Engine{Sources:source(input)}
 if err:=e.Render(context.Background(),p,styled);err!=nil{t.Fatal(err)}
 p.Clips[0].Caption=""
 plain:=filepath.Join(dir,"plain.mp4")
 if err:=e.Render(context.Background(),p,plain);err!=nil{t.Fatal(err)}
 frame:=func(path string)[]byte{b,err:=exec.Command("ffmpeg","-v","error","-i",path,"-frames:v","1","-f","rawvideo","-pix_fmt","rgb24","-threads","1","-").Output();if err!=nil{t.Fatal(err)};return b}
 a,b:=frame(styled),frame(plain)
 if len(a)!=180*320*3||len(b)!=len(a){t.Fatal("incorrect frame dimensions")}
 if bytes.Equal(a,b){t.Fatal("caption did not change output")}
 if a[0]<15||a[0]>50||a[1]<45||a[1]>85||a[2]<75||a[2]>115{t.Fatalf("incorrect background pixel %v",a[:3])}
}
