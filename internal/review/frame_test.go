package review

import (
 "bytes"
 "context"
 "errors"
 "image/jpeg"
 "os/exec"
 "path/filepath"
 "testing"
)

func TestFrame(t *testing.T){
 path:=filepath.Join(t.TempDir(),"input.mp4")
 if b,e:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=red:s=160x90:r=30:d=1","-f","lavfi","-i","color=blue:s=160x90:r=30:d=1","-filter_complex","[0:v][1:v]concat=n=2:v=1:a=0","-c:v","libx264","-threads","1",path).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 x:=New()
 for _,tc:=range []struct{ms int64;blue bool}{{200,false},{1200,true}}{
  b,e:=x.Frame(context.Background(),path,tc.ms,128);if e!=nil{t.Fatal(e)}
  img,e:=jpeg.Decode(bytes.NewReader(b));if e!=nil{t.Fatal(e)}
  if img.Bounds().Dx()!=128||img.Bounds().Dy()!=72{t.Fatal(img.Bounds())}
  r,_,bl,_:=img.At(64,36).RGBA()
  if (!tc.blue&&(r<40000||bl>15000))||(tc.blue&&(bl<40000||r>15000)){t.Fatalf("incorrect frame at %d: %d %d",tc.ms,r,bl)}
 }
 if _,e:=x.Frame(context.Background(),path,3000,128);!errors.Is(e,ErrNoFrame){t.Fatal(e)}
 if _,e:=x.Frame(context.Background(),path,-1,128);!errors.Is(e,ErrInvalid){t.Fatal(e)}
 if _,e:=x.Frame(context.Background(),path,0,641);!errors.Is(e,ErrInvalid){t.Fatal(e)}
 x.slot<-struct{}{}
 if _,e:=x.Frame(context.Background(),path,0,128);!errors.Is(e,ErrBusy){t.Fatal(e)}
 <-x.slot
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,e:=x.Frame(ctx,path,0,128);e==nil{t.Fatal("cancel ignored")}
}
