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

func TestComparison(t *testing.T){
 dir:=t.TempDir()
 makeVideo:=func(color,size string)string{
  t.Helper()
  path:=filepath.Join(dir,color+".mp4")
  if b,err:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color="+color+":s="+size+":r=30:d=1","-c:v","libx264","-threads","1",path).CombinedOutput();err!=nil{t.Fatalf("%v %s",err,b)}
  return path
 }
 a,b,c:=makeVideo("red","160x96"),makeVideo("blue","160x96"),makeVideo("green","96x160")
 e:=New();ctx:=context.Background()
 data,err:=e.Compare(ctx,a,b,[]int64{0,500},160);if err!=nil{t.Fatal(err)}
 img,err:=jpeg.Decode(bytes.NewReader(data));if err!=nil||img.Bounds().Dx()!=320||img.Bounds().Dy()!=320{t.Fatal(err)}
 for _,y:=range []int{80,240}{
  r,_,bl,_:=img.At(80,y).RGBA();if r<50000||bl>15000{t.Fatal("before column incorrect")}
  r,_,bl,_=img.At(240,y).RGBA();if bl<50000||r>15000{t.Fatal("after column incorrect")}
 }
 if _,err=e.Compare(ctx,a,c,[]int64{0},160);!errors.Is(err,ErrInvalid){t.Fatal(err)}
 if _,err=e.Compare(ctx,a,b,[]int64{2000},160);!errors.Is(err,ErrNoFrame){t.Fatal(err)}
 for _,times:=range [][]int64{nil,{0,0},{-1},{0,1,2,3,4}}{if _,err=e.Compare(ctx,a,b,times,160);!errors.Is(err,ErrInvalid){t.Fatal(err)}}
 e.slot<-struct{}{}
 if _,err=e.Compare(ctx,a,b,[]int64{0},160);!errors.Is(err,ErrBusy){t.Fatal(err)}
 <-e.slot
}
