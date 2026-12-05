package timeline

import "fmt"

// Motion values are scalar fields so persisted projects remain independent copies.
func (c Clip) ZoomRange() (int,int) {
 from,to:=c.ZoomFrom,c.ZoomTo
 if from==0{from=100}
 if to==0{to=from}
 return from,to
}

func (c Clip) HasMotion() bool {
 from,to:=c.ZoomRange()
 return from!=100||to!=100||c.PanX!=0||c.PanY!=0
}

func validateMotion(p Project) error {
 for i,c:=range p.Clips{
  from,to:=c.ZoomRange()
  if from<100||from>200||to<100||to>200{return fmt.Errorf("invalid zoom at clip %d: use 100 to 200 percent",i)}
  if c.PanX< -100||c.PanX>100||c.PanY< -100||c.PanY>100{return fmt.Errorf("invalid pan at clip %d",i)}
  if (c.PanX!=0||c.PanY!=0)&&from==100&&to==100{return fmt.Errorf("pan requires zoom at clip %d",i)}
  if c.HasMotion()&&int64(p.Width)*int64(p.Height)>2073600{return fmt.Errorf("motion requires at most 2073600 output pixels")}
 }
 return nil
}
