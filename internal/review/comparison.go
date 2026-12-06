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

const MaxComparisonSamples=4

func ValidComparisonTimes(times []int64)bool{
 return len(times)<=MaxComparisonSamples&&ValidMetricTimes(times)
}

// Compare places before/after frames in left/right columns. One shared
// review slot covers the entire bounded operation; no partial results.
func(e *Extractor) Compare(ctx context.Context,before,after string,times []int64,edge int)([]byte,error){
 if !ValidComparisonTimes(times)||edge<64||edge>320{return nil,ErrInvalid}
 select{case e.slot<-struct{}{}:defer func(){<-e.slot}();default:return nil,ErrBusy}
 ctx,cancel:=context.WithTimeout(ctx,60*time.Second);defer cancel()
 canvas:=image.NewRGBA(image.Rect(0,0,2*edge,len(times)*edge))
 draw.Draw(canvas,canvas.Bounds(),image.NewUniform(color.RGBA{R:20,G:20,B:20,A:255}),image.Point{},draw.Src)
 for row,at:=range times{
  var size image.Point
  for col,path:=range []string{before,after}{
   if err:=ctx.Err();err!=nil{return nil,err}
   data,err:=extractFrame(ctx,path,at,edge);if err!=nil{return nil,err}
   img,err:=jpeg.Decode(bytes.NewReader(data));if err!=nil{return nil,err}
   b:=img.Bounds()
   if col==0{size=b.Size()}else if size!=b.Size(){return nil,ErrInvalid}
   x,y:=col*edge+(edge-b.Dx())/2,row*edge+(edge-b.Dy())/2
   draw.Draw(canvas,image.Rect(x,y,x+b.Dx(),y+b.Dy()),img,b.Min,draw.Src)
  }
 }
 if err:=ctx.Err();err!=nil{return nil,err}
 var out boundedBuffer
 if err:=jpeg.Encode(&out,canvas,&jpeg.Options{Quality:85});err!=nil{return nil,err}
 return out.Bytes(),nil
}
