package timeline

import "fmt"

const MaxSoundEffects=8

type EffectVolume int
type EffectFade int64

// SoundEffect times are on the final composition, after video overlaps.
// StartMS selects a point in the imported audio source.
type SoundEffect struct{
 MediaID string `json:"media_id"`
 AtMS int64 `json:"at_ms"`
 StartMS int64 `json:"start_ms"`
 DurationMS int64 `json:"duration_ms"`
 Volume EffectVolume `json:"volume,omitempty"`
 FadeInMS EffectFade `json:"fade_in_ms,omitempty"`
 FadeOutMS EffectFade `json:"fade_out_ms,omitempty"`
}
func validateSoundEffects(p Project)error{
 if len(p.SoundEffects)>MaxSoundEffects{return fmt.Errorf("too many sound effects")}
 total:=p.OutputDurationMS()
 for i,e:=range p.SoundEffects{
  if !mediaID.MatchString(e.MediaID)||e.AtMS<0||e.AtMS>total||e.StartMS<0||e.StartMS>3600000||e.DurationMS<100||e.DurationMS>10000||e.DurationMS>total-e.AtMS||e.DurationMS>3600000-e.StartMS{return fmt.Errorf("invalid sound effect interval %d",i)}
  if e.Volume<0||e.Volume>200{return fmt.Errorf("invalid sound effect volume %d",i)}
  if e.FadeInMS<0||e.FadeOutMS<0||e.FadeInMS>2000||e.FadeOutMS>2000||int64(e.FadeInMS)+int64(e.FadeOutMS)>e.DurationMS{return fmt.Errorf("invalid sound effect fade %d",i)}
 }
 return nil
}
