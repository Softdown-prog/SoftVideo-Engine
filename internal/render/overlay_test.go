package render

import (
 "bytes"
 "context"
 "image"
 "image/color"
 "image/png"
 "os"
 "os/exec"
 "path/filepath"
 "testing"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/media"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)
func TestOverlayRender(t *testing.T){
 ctx:=context.Background()
 dir:=t.TempDir()
 store,err:=media.NewStore(filepath.Join(dir,"media"),8<<20,media.FFprobe{});if err!=nil{t.Fatal(err)}
 input:=filepath.Join(dir,"source.mp4")
 if b,e:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=blue:s=160x96:r=30:d=2","-f","lavfi","-i","sine=frequency=440:sample_rate=48000:duration=2","-c:v","libx264","-threads","1","-c:a","aac","-shortest",input).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 f,err:=os.Open(input);if err!=nil{t.Fatal(err)}
 video,err:=store.Import(ctx,f);f.Close();if err!=nil{t.Fatal(err)}
 img:=image.NewNRGBA(image.Rect(0,0,32,32))
 for y:=0;y<32;y++{for x:=0;x<16;x++{img.SetNRGBA(x,y,color.NRGBA{R:255,A:255})}}
 var b bytes.Buffer
 if err=png.Encode(&b,img);err!=nil{t.Fatal(err)}
 logo,err:=store.ImportPNG(ctx,&b);if err!=nil{t.Fatal(err)}
 p:=timeline.Project{Version:1,Width:160,Height:96,FPS:30,AudioMode:"original",OverlayID:logo.ID,OverlayX:8,OverlayY:8,OverlayWidth:32,OverlayHeight:32,OverlayOpacity:50,Clips:[]timeline.Clip{{MediaID:video.ID,DurationMS:1000},{MediaID:video.ID,StartMS:1000,DurationMS:1000,CrossfadeMS:400,TransitionKind:timeline.TransitionBlack}}}
 out:=filepath.Join(dir,"out.mp4")
 e:=Engine{Sources:store}
 if err=e.Render(ctx,p,out);err!=nil{t.Fatal(err)}
 if err=verifyFrames(ctx,out,48);err!=nil{t.Fatal(err)}
 if ok,err:=hasAudio(ctx,out);err!=nil||!ok{t.Fatal("audio lost",err)}
 raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:v:0","-pix_fmt","rgb24","-threads","1","-f","rawvideo","-").Output()
 const stride=160*96*3
 if err!=nil||len(raw)!=48*stride{t.Fatal(len(raw),err)}
 pixel:=func(frame,x,y int)[]byte{i:=frame*stride+(y*160+x)*3;return raw[i:i+3]}
 for _,frame:=range []int{2,24,45}{
  v:=pixel(frame,14,20)
  if v[0]<90||v[0]>165{t.Fatal("logo opacity or position changed",frame,v)}
 }
 v:=pixel(2,32,20);if v[0]>30||v[2]<210{t.Fatal("transparent pixels not preserved",v)}
 p.OverlayID=video.ID
 bad:=filepath.Join(dir,"bad.mp4")
 if err=e.Render(ctx,p,bad);err==nil{t.Fatal("non PNG used as overlay")}
 if _,err=os.Stat(bad);!os.IsNotExist(err){t.Fatal("partial output published")}
}
