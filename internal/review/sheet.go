package review

import (
 "bytes"
 "context"
 "image"
 "image/color"
 "image/draw"
 "image/jpeg"
 "time"
)

// Sheet returns a row-major contact sheet with fixed square cells.
// Timestamps must be strictly increasing; each cell preserves aspect ratio.
func(e *Extractor)Sheet(ctx context.Context,path string,times []int64,edge,columns int)([]byte,error){
 if len(times)<2||len(times)>12||edge<64||edge>320||columns<1||columns>4||columns>len(times){return nil,ErrInvalid}
 for i,t:=range times{if t<0||t>3600000||(i>0&&t<=times[i-1]){return nil,ErrInvalid}}
 select{case e.slot<-struct{}{}:defer func(){<-e.slot}();default:return nil,ErrBusy}
 ctx,cancel:=context.WithTimeout(ctx,60*time.Second);defer cancel()
 rows:=(len(times)+columns-1)/columns
 canvas:=image.NewRGBA(image.Rect(0,0,columns*edge,rows*edge))
 draw.Draw(canvas,canvas.Bounds(),image.NewUniform(color.RGBA{R:20,G:20,B:20,A:255}),image.Point{},draw.Src)
 for i,t:=range times{
  if err:=ctx.Err();err!=nil{return nil,err}
  data,err:=extractFrame(ctx,path,t,edge);if err!=nil{return nil,err}
  img,err:=jpeg.Decode(bytes.NewReader(data));if err!=nil{return nil,err}
  b:=img.Bounds()
  x:=i%columns*edge+(edge-b.Dx())/2
  y:=i/columns*edge+(edge-b.Dy())/2
  draw.Draw(canvas,image.Rect(x,y,x+b.Dx(),y+b.Dy()),img,b.Min,draw.Src)
 }
 if err:=ctx.Err();err!=nil{return nil,err}
 var out boundedBuffer
 if err:=jpeg.Encode(&out,canvas,&jpeg.Options{Quality:85});err!=nil{return nil,err}
 return out.Bytes(),nil
}
