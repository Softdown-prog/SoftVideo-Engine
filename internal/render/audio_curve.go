package render

import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func audioCrossfadeFilter(c timeline.Clip)string{
 base:="acrossfade=d="+seconds(c.CrossfadeMS)
 if c.AudioCurve==""{return base} // Preserve the exact legacy graph.
 name,_:=c.AudioCurve.FFmpegCurve() // Project already validated.
 return fmt.Sprintf("%s:c1=%s:c2=%s",base,name,name)
}
