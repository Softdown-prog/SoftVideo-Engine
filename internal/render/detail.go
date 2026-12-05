package render

import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

// Keep the omitted scale mode byte-for-byte compatible with the old filter.
func fitScale(w,h int,c timeline.Clip)string{
 s:=fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease:force_divisible_by=2",w,h)
 switch c.ScaleMode{
 case timeline.ScaleBicubic:s+=":flags=bicubic"
 case timeline.ScaleLanczos:s+=":flags=lanczos"
 case timeline.ScaleNearest:s+=":flags=neighbor"
 }
 return s
}

// Work on the fitted source, before padding and captions. Denoise before
// sharpening to avoid enhancing noise. Explicit coefficients keep the cost
// and visual strength bounded.
func detailFilters(c timeline.Clip)string{
 s:=""
 if c.Denoise>0{
  v:=float64(c.Denoise)/100
  s+=fmt.Sprintf(",hqdn3d=%.2f:%.2f:%.2f:%.2f",4*v,3*v,6*v,4.5*v)
 }
 if c.Sharpness>0{s+=fmt.Sprintf(",unsharp=5:5:%.2f:5:5:0",0.8*float64(c.Sharpness)/100)}
 return s
}
