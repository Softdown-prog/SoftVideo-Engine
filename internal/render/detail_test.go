package render

import (
 "context"
 "math"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestDetailOrder(t *testing.T){
 c:=timeline.Clip{DurationMS:1000,ScaleMode:timeline.ScaleLanczos,Denoise:100,Sharpness:100,Brightness:10,Caption:"test"}
 p:=timeline.Project{Width:160,Height:120,FPS:30,Margin:8}
 for _,zoom:=range []int{0,120}{
  c.ZoomFrom=zoom
  f:=videoFilter(p,c,"caption.txt")
  for _,part:=range []string{"eq=","flags=lanczos,hqdn3d=4.00:3.00:6.00:4.50,unsharp=5:5:0.80:5:5:0,pad=","drawtext="}{
   if !strings.Contains(f,part){t.Fatal(f)}
  }
 }
 if fitScale(160,120,timeline.Clip{})!="scale=160:120:force_original_aspect_ratio=decrease:force_divisible_by=2"||detailFilters(timeline.Clip{})!=""{t.Fatal("legacy filter changed")}
}

func TestDetailRenderPixels(t *testing.T){
 dir:=t.TempDir()
 src:=filepath.Join(dir,"edge.mp4")
 if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=0x303030:s=16x16:r=30:d=1,drawbox=x=8:y=0:w=8:h=16:c=0xd0d0d0:t=fill","-c:v","libx264","-crf","0","-threads","1",src).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
 render:=func(name,input string,c timeline.Clip)[]byte{
  t.Helper()
  c.MediaID="test";c.DurationMS=1000
  p:=timeline.Project{Version:1,Width:128,Height:128,FPS:30,EncodingProfile:timeline.EncodingHigh,Clips:[]timeline.Clip{c}}
  out:=filepath.Join(dir,name+".mp4")
  if err:=(Engine{Sources:source(input)}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
  if err:=verifyFrames(context.Background(),out,30);err!=nil{t.Fatal(err)}
  raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-frames:v","1","-pix_fmt","gray","-threads","1","-f","rawvideo","-").Output()
  if err!=nil||len(raw)!=128*128{t.Fatal("invalid frame",len(raw),err)}
  return raw
 }
 at:=func(b []byte,x int)int{return int(b[64*128+x])}
 nearest:=render("nearest",src,timeline.Clip{ScaleMode:timeline.ScaleNearest})
 cubic:=render("cubic",src,timeline.Clip{ScaleMode:timeline.ScaleBicubic})
 lanczos:=render("lanczos",src,timeline.Clip{ScaleMode:timeline.ScaleLanczos})
 if at(nearest,64)-at(nearest,63)<120||at(nearest,64)-at(nearest,63)<=at(cubic,64)-at(cubic,63)+50{t.Fatal("nearest did not preserve abrupt edge")}
 if string(lanczos)==string(cubic){t.Fatal("scale modes produced identical frames")}
 // Test sharpening separately on a genuinely blurred edge at native size.
 soft:=filepath.Join(dir,"soft.mp4")
 if b,err:=exec.Command("ffmpeg","-v","error","-filter_threads","1","-f","lavfi","-i","color=0x303030:s=128x128:r=30:d=1,drawbox=x=64:y=0:w=64:h=128:c=0xd0d0d0:t=fill,gblur=sigma=1.5","-c:v","libx264","-crf","0","-threads","1",soft).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
 plain:=render("soft",soft,timeline.Clip{})
 sharp:=render("sharp",soft,timeline.Clip{Sharpness:100})
 edgeEnergy:=func(b []byte)int{
  sum:=0
  for x:=48;x<80;x++{d:=at(b,x+1)-at(b,x);sum+=d*d}
  return sum
 }
 // Aggregate the gradient over the edge rather than assuming sharpening
 // increases a particular pixel pair after lossy H.264 encoding.
 if edgeEnergy(sharp)*100<edgeEnergy(plain)*110{t.Fatalf("sharpness did not enhance edge energy: %d vs %d",edgeEnergy(sharp),edgeEnergy(plain))}
 noise:=filepath.Join(dir,"noise.mp4")
 if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=gray:s=128x128:r=30:d=1,noise=alls=24:allf=u:all_seed=42","-c:v","libx264","-crf","0","-threads","1",noise).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
 original:=render("noisy",noise,timeline.Clip{})
 clean:=render("clean",noise,timeline.Clip{Denoise:100})
 deviation:=func(b []byte)float64{
  var sum,squares float64
  for _,v:=range b{x:=float64(v);sum+=x;squares+=x*x}
  n:=float64(len(b));return math.Sqrt(squares/n-(sum/n)*(sum/n))
 }
 if deviation(clean)>=deviation(original){t.Fatalf("noise not reduced: %.2f >= %.2f",deviation(clean),deviation(original))}
}
