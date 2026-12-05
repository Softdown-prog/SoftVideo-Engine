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

func TestCaptionTypographyFilter(t *testing.T){
 p:=timeline.Project{Width:320,Height:180}
 expected:=",drawtext=font=DejaVu Sans:textfile=caption.txt:expansion=none:fontcolor=white:fontsize=20:box=1:boxcolor=black@0.65:boxborderw=4:x=(w-tw)/2:y=h*0.05"
 if got:=captionFilter(p,"top",20,"caption.txt");got!=expected{t.Fatal("legacy changed",got)}
 p.CaptionFont="mono_bold";p.CaptionColor="ffdd00";p.CaptionStroke=2;p.CaptionStrokeColor="112233";p.CaptionShadowX=-2;p.CaptionShadowY=3;p.CaptionShadowColor="333333";p.CaptionBoxMode="custom";p.CaptionBoxColor="123456";p.CaptionBoxOpacity=40;p.CaptionBoxPadding=8;p.CaptionAlign="right"
 f:=captionFilter(p,"top",20,"caption.txt")
 for _,part:=range []string{"fontfile=/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf","fontcolor=0xffdd00","boxcolor=0x123456@0.40","boxborderw=8","borderw=2:bordercolor=0x112233","shadowx=-2:shadowy=3:shadowcolor=0x333333","x=w-tw-w*0.05","expansion=none"}{if !strings.Contains(f,part){t.Fatal(part,f)}}
}

func TestCaptionTypographyRender(t *testing.T){
 dir:=t.TempDir()
 input:=filepath.Join(dir,"source.mp4")
 if b,e:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=black:s=320x180:r=30:d=1","-c:v","libx264","-threads","1",input).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 for _,font:=range timeline.CaptionFonts()[1:]{
  t.Run(font,func(t *testing.T){
   path:=strings.TrimPrefix(captionFont(timeline.CaptionFont(font)),"fontfile=")
   if _,err:=os.Stat(path);err!=nil{t.Fatal("required font missing",err)}
   p:=timeline.Project{Version:1,Width:320,Height:180,FPS:30,CaptionFont:timeline.CaptionFont(font),CaptionColor:"FFFF00",CaptionAlign:"right",CaptionBoxMode:"custom",CaptionBoxColor:"0033FF",CaptionBoxOpacity:100,CaptionBoxPadding:6,CaptionStroke:1,CaptionStrokeColor:"FF0000",CaptionShadowX:2,CaptionShadowY:2,Clips:[]timeline.Clip{{MediaID:"test",DurationMS:400,Captions:[]timeline.TimedCaption{{Text:"RPG",Position:"top",Size:32,EndMS:400}}}}}
   out:=filepath.Join(dir,font+".mp4")
   if err:=(Engine{Sources:source(input)}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
   if err:=verifyFrames(context.Background(),out,12);err!=nil{t.Fatal(err)}
   raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-frames:v","1","-pix_fmt","rgb24","-threads","1","-f","rawvideo","-").Output()
   if err!=nil||len(raw)!=320*180*3{t.Fatal(len(raw),err)}
   yellow,blue,left:=0,0,0
   for i:=0;i<len(raw);i+=3{
    r,g,b:=raw[i],raw[i+1],raw[i+2]
    if r>170&&g>170&&b<90{yellow++;if (i/3)%320<160{left++}}
    if r<65&&g<110&&b>170{blue++}
   }
   if yellow<30||blue<30||left>0{t.Fatal("caption style or alignment missing",yellow,blue,left)}
  })
 }
}
