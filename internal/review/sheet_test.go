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

func TestSheet(t *testing.T){
 path:=filepath.Join(t.TempDir(),"input.mp4")
 if b,e:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=red:s=160x90:r=30:d=1","-f","lavfi","-i","color=blue:s=160x90:r=30:d=1","-filter_complex","[0:v][1:v]concat=n=2:v=1:a=0","-c:v","libx264","-threads","1",path).CombinedOutput();e!=nil{t.Fatalf("%v %s",e,b)}
 x:=New()
 data,err:=x.Sheet(context.Background(),path,[]int64{200,1200,1500},128,2);if err!=nil{t.Fatal(err)}
 img,err:=jpeg.Decode(bytes.NewReader(data));if err!=nil{t.Fatal(err)}
 if img.Bounds().Dx()!=256||img.Bounds().Dy()!=256{t.Fatal(img.Bounds())}
 for _,tc:=range []struct{x,y int;blue bool}{{64,64,false},{192,64,true},{64,192,true}}{
  r,_,b,_:=img.At(tc.x,tc.y).RGBA()
  if (!tc.blue&&(r<40000||b>15000))||(tc.blue&&(b<40000||r>15000)){t.Fatalf("incorrect cell: %d %d",r,b)}
 }
 r,g,b,_:=img.At(192,192).RGBA()
 if r>10000||g>10000||b>10000{t.Fatal("unused cell is not dark")}
 for _,times:=range [][]int64{{0},{500,100},{100,100},{-1,0},make([]int64,13)}{
  if _,err=x.Sheet(context.Background(),path,times,128,2);!errors.Is(err,ErrInvalid){t.Fatal(err)}
 }
 if _,err=x.Sheet(context.Background(),path,[]int64{0,3000},128,2);!errors.Is(err,ErrNoFrame){t.Fatal(err)}
 x.slot<-struct{}{}
 if _,err=x.Sheet(context.Background(),path,[]int64{0,100},128,2);!errors.Is(err,ErrBusy){t.Fatal(err)}
 <-x.slot
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,err=x.Sheet(ctx,path,[]int64{0,100},128,2);err==nil{t.Fatal("cancel ignored")}
}
