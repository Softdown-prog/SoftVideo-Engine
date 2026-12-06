package render

import (
 "fmt"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

// Filters run only on real original audio, after retiming and resampling.
func originalAudioFilters(p timeline.Project)string{
 s:=""
 if p.AudioDenoise>0{s+=fmt.Sprintf("afftdn=nr=%d:nf=-40,",p.AudioDenoise)}
 for _,b:=range []struct{freq int;gain timeline.EQGain}{{120,p.EQBass},{1000,p.EQMid},{6000,p.EQTreble}}{
  if b.gain!=0{s+=fmt.Sprintf("equalizer=f=%d:t=q:w=1:g=%d,",b.freq,b.gain)}
 }
 return s
}
