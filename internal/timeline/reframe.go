package timeline

import "fmt"

type CropPercent int
type CropOffset int
type MotionCurve string

func MotionCurves()[]string{return []string{"","linear","ease_in","ease_out","ease_in_out"}}
func(c Clip) HasCrop()bool{return c.CropPercent!=0&&c.CropPercent!=100}

func validateReframe(p Project)error{
 for i,c:=range p.Clips{
  if c.CropPercent!=0&&(c.CropPercent<50||c.CropPercent>100){return fmt.Errorf("invalid crop percent at clip %d",i)}
  if c.CropX< -100||c.CropX>100||c.CropY< -100||c.CropY>100{return fmt.Errorf("invalid crop offset at clip %d",i)}
  if !c.HasCrop()&&(c.CropX!=0||c.CropY!=0){return fmt.Errorf("crop offset requires active crop at clip %d",i)}
  if c.HasCrop()&&int64(p.Width)*int64(p.Height)>2073600{return fmt.Errorf("crop requires at most 2073600 output pixels")}
  if !oneOf(string(c.MotionCurve),MotionCurves()){return fmt.Errorf("invalid motion curve at clip %d",i)}
  if c.MotionCurve!=""&&c.MotionCurve!="linear"&&!c.HasMotion(){return fmt.Errorf("easing requires active zoom or pan at clip %d",i)}
 }
 return nil
}
