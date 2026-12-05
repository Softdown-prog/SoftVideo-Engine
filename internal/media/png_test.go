package media

import (
 "bytes"
 "context"
 "errors"
 "image"
 "image/color"
 "image/png"
 "os"
 "strings"
 "testing"
)

func TestPNGImport(t *testing.T){
 ctx:=context.Background()
 root:=t.TempDir()
 s,err:=NewStore(root,MaxPNGBytes,fakeProbe{});if err!=nil{t.Fatal(err)}
 img:=image.NewNRGBA(image.Rect(0,0,32,16))
 img.SetNRGBA(8,8,color.NRGBA{R:255,A:128})
 var b bytes.Buffer
 if err=png.Encode(&b,img);err!=nil{t.Fatal(err)}
 data:=append(append([]byte(nil),b.Bytes()...),[]byte("trailing junk")...)
 a,err:=s.ImportPNG(ctx,bytes.NewReader(data));if err!=nil||a.Kind!=PNGKind{t.Fatal(a,err)}
 path,err:=s.PNGSource(a.ID);if err!=nil{t.Fatal(err)}
 raw,err:=os.ReadFile(path);if err!=nil||bytes.Contains(raw,[]byte("trailing junk"))||int64(len(raw))!=a.Bytes{t.Fatal("not normalized",err)}
 decoded,err:=png.Decode(bytes.NewReader(raw));if err!=nil{t.Fatal(err)}
 if v:=color.NRGBAModel.Convert(decoded.At(8,8)).(color.NRGBA);v.R<250||v.A!=128{t.Fatal("alpha changed",v)}
 if _,err=s.Source(a.ID);!errors.Is(err,ErrInvalid){t.Fatal("PNG accepted as video",err)}
 video,err:=s.Import(ctx,strings.NewReader("video"));if err!=nil{t.Fatal(err)}
 if _,err=s.PNGSource(video.ID);!errors.Is(err,ErrInvalid){t.Fatal("video accepted as PNG",err)}
 if _,err=s.PNGSource("../secret");!errors.Is(err,ErrNotFound){t.Fatal(err)}
 for _,bad:=range [][]byte{nil,[]byte("not png"),b.Bytes()[:24]}{
  if _,err=s.ImportPNG(ctx,bytes.NewReader(bad));!errors.Is(err,ErrInvalid){t.Fatal(err)}
 }
 var large bytes.Buffer
 if err=png.Encode(&large,image.NewNRGBA(image.Rect(0,0,1025,1)));err!=nil{t.Fatal(err)}
 if _,err=s.ImportPNG(ctx,&large);!errors.Is(err,ErrInvalid){t.Fatal(err)}
 if _,err=s.ImportPNG(ctx,bytes.NewReader(make([]byte,MaxPNGBytes+1)));!errors.Is(err,ErrTooLarge){t.Fatal(err)}
 s.slot<-struct{}{}
 if _,err=s.ImportPNG(ctx,bytes.NewReader(b.Bytes()));!errors.Is(err,ErrBusy){t.Fatal(err)}
 <-s.slot
 reopened,err:=NewStore(root,MaxPNGBytes,fakeProbe{});if err!=nil{t.Fatal(err)}
 if _,err=reopened.PNGSource(a.ID);err!=nil{t.Fatal(err)}
 entries,err:=os.ReadDir(root);if err!=nil||len(entries)!=2{t.Fatal(entries,err)}
}
