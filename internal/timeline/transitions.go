package timeline

import "fmt"

// Fade durations are measured in milliseconds on the local clip timeline.
func validateTransitions(p Project) error {
 for i,c:=range p.Clips {
  if c.FadeInMS<0 || c.FadeOutMS<0 || c.FadeInMS>10000 || c.FadeOutMS>10000 ||
   c.FadeInMS+c.FadeOutMS>c.DurationMS {
   return fmt.Errorf("invalid fade duration at clip %d",i)
  }
 }
 return nil
}
