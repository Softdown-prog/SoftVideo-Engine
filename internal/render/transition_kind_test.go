package render

import (
 "context"
 "os/exec"
 "path/filepath"
 "testing"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func TestTransitionCatalogRender(t *testing.T){
 dir:=t.TempDir()
 sources:=audioSources{}
 for _,color:=range []string{"red","blue"}{
  path:=filepath.Join(dir,color+".mp4")
  if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color="+color+":s=160x96:r=30:d=1","-f","lavfi","-i","sine=frequency=440:sample_rate=48000:duration=1","-c:v","libx264","-threads","1","-c:a","aac","-shortest",path).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
  sources[color]=path
 }
 for _,name:=range timeline.TransitionKinds(){
  label:=name;if label==""{label="legacy"}
  t.Run(label,func(t *testing.T){
   p:=timeline.Project{Version:1,Width:160,Height:96,FPS:30,AudioMode:"original",Clips:[]timeline.Clip{{MediaID:"red",DurationMS:1000},{MediaID:"blue",DurationMS:1000,CrossfadeMS:400,TransitionKind:timeline.TransitionKind(name)}}}
   out:=filepath.Join(dir,label+".mp4")
   if err:=(Engine{Sources:sources}).Render(context.Background(),p,out);err!=nil{t.Fatal(err)}
   if err:=verifyFrames(context.Background(),out,48);err!=nil{t.Fatal(err)}
   pcm,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:a:0","-ac","1","-ar","48000","-f","s16le","-").Output()
   if err!=nil||len(pcm)<int(1.55*48000*2)||len(pcm)>int(1.65*48000*2){t.Fatal("audio duration mismatch",len(pcm),err)}
   raw,err:=exec.Command("ffmpeg","-v","error","-i",out,"-map","0:v:0","-vf","scale=8:8:flags=neighbor,format=rgb24","-f","rawvideo","-threads","1","-").Output()
   const stride=8*8*3
   if err!=nil||len(raw)!=48*stride{t.Fatal("unexpected video data",len(raw),err)}
   pixel:=func(frame,x,y int)[]byte{i:=frame*stride+(y*8+x)*3;return raw[i:i+3]}
   red:=func(v []byte)bool{return v[0]>170&&v[2]<70}
   blue:=func(v []byte)bool{return v[2]>170&&v[0]<70}
   if !red(pixel(2,4,4))||!blue(pixel(45,4,4)){t.Fatal("incorrect endpoints")}
   switch name{
   case "","fade":
    v:=pixel(24,4,4);if v[0]<60||v[2]<60{t.Fatal("not a blend",v)}
   case "fadeblack","fadewhite":
    // The FFmpeg curves reach the neutral color inside the overlap, not
    // necessarily at half its duration. Preserve the luminance thresholds.
    start:=int((p.Clips[0].DurationMS-p.Clips[1].CrossfadeMS)*int64(p.FPS)/1000)
    end:=int(p.Clips[0].DurationMS*int64(p.FPS)/1000)
    neutral:=0
    for frame:=start;frame<end;frame++{
     v:=pixel(frame,4,4)
     if (name=="fadeblack"&&v[0]<=65&&v[1]<=65&&v[2]<=65)||(name=="fadewhite"&&v[0]>=190&&v[1]>=190&&v[2]>=190){neutral++}
    }
    if neutral<2{t.Fatal("neutral color missing inside overlap",neutral)}
   case "radial","circleopen","circleclose","zoomin","hblur":
    // Endpoints and duration checked here; patterned midpoint comparisons
    // live in TestAdvancedTransitionPatterns.
   default:
    // Wipes and slides have spatially distinct red and blue regions.
    var nr,nb int
    for y:=0;y<8;y++{for x:=0;x<8;x++{v:=pixel(24,x,y);if red(v){nr++};if blue(v){nb++}}}
    if nr<8||nb<8{t.Fatal("missing spatial transition",nr,nb)}
   }
  })
 }
}
