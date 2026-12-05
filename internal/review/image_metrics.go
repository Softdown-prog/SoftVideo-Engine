package review

import (
 "image"
 "math"
)

const MetricsEdge = 320
const MaxMetricSamples = 8

type ImageSample struct {
 AtMS int64 `json:"at_ms"`
 Width int `json:"width"`
 Height int `json:"height"`
 MeanLuma float64 `json:"mean_luma"`
 LumaStdDev float64 `json:"luma_stddev"`
 DarkPercent float64 `json:"dark_percent"`
 BrightPercent float64 `json:"bright_percent"`
 GradientRMS float64 `json:"gradient_rms"`
}

type ImageMetricsReport struct {
 Version int `json:"version"`
 MaxEdge int `json:"max_edge"`
 Samples []ImageSample `json:"samples"`
}

func ValidMetricTimes(times []int64)bool{
 if len(times)<1||len(times)>MaxMetricSamples{return false}
 for i,t:=range times{
  if t<0||t>3600000||(i>0&&t<=times[i-1]){return false}
 }
 return true
}

func roundedMetric(v float64)float64{return math.Round(v*100)/100}

// Estimate BT.601 luma from decoded RGB, on a 0..255 scale.
func pixelLuma(img image.Image,x,y int)float64{
 r,g,b,_:=img.At(x,y).RGBA()
 return (0.299*float64(r)+0.587*float64(g)+0.114*float64(b))/257
}

func measureImage(img image.Image,at int64)ImageSample{
 b:=img.Bounds()
 n:=float64(b.Dx()*b.Dy())
 s:=ImageSample{AtMS:at,Width:b.Dx(),Height:b.Dy()}
 if n==0{return s}
 var sum,squares,grad float64
 var dark,bright,edges int
 prev:=make([]float64,b.Dx())
 for y:=b.Min.Y;y<b.Max.Y;y++{
  var left float64
  for x:=b.Min.X;x<b.Max.X;x++{
   v:=pixelLuma(img,x,y);sum+=v;squares+=v*v
   if v<=16{dark++};if v>=239{bright++}
   if x>b.Min.X{d:=v-left;grad+=d*d;edges++}
   i:=x-b.Min.X
   if y>b.Min.Y{d:=v-prev[i];grad+=d*d;edges++}
   left=v;prev[i]=v
  }
 }
 mean:=sum/n
 s.MeanLuma=roundedMetric(mean)
 s.LumaStdDev=roundedMetric(math.Sqrt(max(0,squares/n-mean*mean)))
 s.DarkPercent=roundedMetric(float64(dark)*100/n)
 s.BrightPercent=roundedMetric(float64(bright)*100/n)
 if edges>0{s.GradientRMS=roundedMetric(math.Sqrt(grad/float64(edges)))}
 return s
}
