package timeline

import "fmt"

// All values are signed adjustments in percentage points; zero is neutral.
type Brightness int
type Contrast int
type Saturation int
type Gamma int

const (
 BrightnessMin = -50
 BrightnessMax = 50
 ContrastMin = -50
 ContrastMax = 50
 SaturationMin = -100
 SaturationMax = 100
 GammaMin = -50
 GammaMax = 100
)

func validateColor(p Project) error {
 for i,c:=range p.Clips{
  if c.Brightness<BrightnessMin||c.Brightness>BrightnessMax{return fmt.Errorf("invalid brightness at clip %d",i)}
  if c.Contrast<ContrastMin||c.Contrast>ContrastMax{return fmt.Errorf("invalid contrast at clip %d",i)}
  if c.Saturation<SaturationMin||c.Saturation>SaturationMax{return fmt.Errorf("invalid saturation at clip %d",i)}
  if c.Gamma<GammaMin||c.Gamma>GammaMax{return fmt.Errorf("invalid gamma at clip %d",i)}
 }
 return nil
}
