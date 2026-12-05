package timeline

import "fmt"

type Sharpness int
type Denoise int
type ScaleMode string

const (
 DetailMin = 0
 DetailMax = 100
 ScaleBicubic ScaleMode = "bicubic"
 ScaleLanczos ScaleMode = "lanczos"
 ScaleNearest ScaleMode = "nearest"
)

func ScaleModes()[]string{
 return []string{"",string(ScaleBicubic),string(ScaleLanczos),string(ScaleNearest)}
}

func validateDetail(p Project)error{
 for i,c:=range p.Clips{
  if c.Sharpness<DetailMin||c.Sharpness>DetailMax{return fmt.Errorf("invalid sharpness at clip %d",i)}
  if c.Denoise<DetailMin||c.Denoise>DetailMax{return fmt.Errorf("invalid denoise at clip %d",i)}
  switch c.ScaleMode{
  case "",ScaleBicubic,ScaleLanczos,ScaleNearest:
  default:return fmt.Errorf("invalid scale mode at clip %d",i)
  }
  if (c.Sharpness!=0||c.Denoise!=0||c.ScaleMode!="")&&int64(p.Width)*int64(p.Height)>2073600{
   return fmt.Errorf("detail enhancement supports up to 2073600 pixels")
  }
  // zoompan has its own internal resampling; do not promise nearest-neighbor
  // preservation when the clip uses animated zoom.
  if c.ScaleMode==ScaleNearest&&c.HasMotion(){return fmt.Errorf("nearest scale is incompatible with animated motion at clip %d",i)}
 }
 return nil
}
