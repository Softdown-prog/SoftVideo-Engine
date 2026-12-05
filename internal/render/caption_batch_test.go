package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestSafeAnimatedCaptions(t *testing.T){
 dir:=t.TempDir()
 src:=filepath.Join(dir,"source.mp4")
 if b,e:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=black:s=320x480:r=30:d=1","-c:v","libx264","-threads","1",src).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 p:=timeline.Project{Version:1,Width:320,Height:480,FPS:30,CaptionLayout:"safe",CaptionBoxMode:"none",CaptionFont:"sans_bold",Clips:[]timeline.Clip{{MediaID:"test",DurationMS:1000,Captions:[]timeline.TimedCaption{{Text:"RPG",Position:"top",Size:24,EndMS:1000},{Text:"Jogue agora",Position:"center",Size:20,EndMS:1000,FadeInMS:300,FadeOutMS:300,Color:"FFFF00"},{Text:"JOGUE",Position:"bottom",Size:20,EndMS:1000}}}}}
 out:=filepath.Join(dir,"out.mp4")
 if err:=(Engine{Sources:source(src)}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
 if err:=verifyFrames(context.Background(),out,30);err!=nil{t.Fatal(err)}
 raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-pix_fmt","gray","-threads","1","-f","rawvideo","-").Output()
 if err!=nil||len(raw)!=30*320*480{t.Fatal(len(raw),err)}
 energy:=func(frame,lo,hi int)int{sum:=0;for _,v:=range raw[(frame*480+lo)*320:(frame*480+hi)*320]{sum+=int(v)};return sum}
 mid:=energy(15,160,320)
 if mid<10000||energy(1,160,320)*3>=mid||energy(28,160,320)*3>=mid{t.Fatal("fade missing")}
 if energy(15,0,160)<10000||energy(15,320,480)<10000{t.Fatal("missing top/bottom regions")}
}
