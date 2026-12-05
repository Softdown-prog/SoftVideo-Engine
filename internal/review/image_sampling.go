package review

import (
 "bytes"
 "context"
 "image/jpeg"
 "time"
)

// ImageMetrics samples the completed render, including overlays and borders.
// Use the same timestamps and dimensions when comparing render variants.
func(e *Extractor)ImageMetrics(ctx context.Context,path string,times []int64)(ImageMetricsReport,error){
 if !ValidMetricTimes(times){return ImageMetricsReport{},ErrInvalid}
 select{case e.slot<-struct{}{}:defer func(){<-e.slot}();default:return ImageMetricsReport{},ErrBusy}
 ctx,cancel:=context.WithTimeout(ctx,60*time.Second);defer cancel()
 report:=ImageMetricsReport{Version:1,MaxEdge:MetricsEdge,Samples:make([]ImageSample,0,len(times))}
 for _,at:=range times{
  if err:=ctx.Err();err!=nil{return ImageMetricsReport{},err}
  data,err:=extractFrame(ctx,path,at,MetricsEdge);if err!=nil{return ImageMetricsReport{},err}
  img,err:=jpeg.Decode(bytes.NewReader(data));if err!=nil{return ImageMetricsReport{},err}
  report.Samples=append(report.Samples,measureImage(img,at))
 }
 if err:=ctx.Err();err!=nil{return ImageMetricsReport{},err}
 return report,nil
}
