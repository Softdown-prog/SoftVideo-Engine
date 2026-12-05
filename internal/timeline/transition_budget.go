package timeline

import "fmt"

// Horizontal blur has a substantially higher per-pixel cost than a wipe.
// Bound the total overlap as well as frame dimensions and frequency.
func validateTransitionBudget(p Project)error{
 var blurMS int64
 for _,c:=range p.Clips{
  if c.TransitionKind==TransitionHBlur{blurMS+=c.CrossfadeMS}
 }
 if blurMS==0{return nil}
 if blurMS>2000||p.FPS>30||p.Width>1280||p.Height>1280||int64(p.Width)*int64(p.Height)>921600{
  return fmt.Errorf("horizontal blur requires at most 2 seconds total overlap, 30 fps, 1280 pixels per side and 921600 pixels per frame")
 }
 return nil
}
