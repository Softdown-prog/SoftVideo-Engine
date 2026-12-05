package render

import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

// Apply EQ to source pixels before scaling, padding, zoom and text.
// Neutral clips bypass the filter entirely to preserve legacy rendering.
func colorFilter(c timeline.Clip)string{
 if c.Brightness==0&&c.Contrast==0&&c.Saturation==0&&c.Gamma==0{return ""}
 return fmt.Sprintf("eq=brightness=%.2f:contrast=%.2f:saturation=%.2f:gamma=%.2f,",float64(c.Brightness)/100,1+float64(c.Contrast)/100,1+float64(c.Saturation)/100,1+float64(c.Gamma)/100)
}
