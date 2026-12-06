package timeline

import "fmt"

type EQGain int
type NoiseReduction int
type LoudnessTarget int
type DuckingStrength int

func(p Project) HasAudioProcessing()bool{
 return p.EQBass!=0||p.EQMid!=0||p.EQTreble!=0||p.AudioDenoise!=0
}
func(p Project) HasAdvancedAudio()bool{
 return p.HasAudioProcessing()||p.LoudnessLUFS!=0||p.Ducking!=0||len(p.SoundEffects)>0
}
func(p Project) OutputDurationMS()int64{
 var duration int64
 for _,c:=range p.Clips{duration+=c.DurationMS-c.CrossfadeMS}
 return duration
}

func validateAdvancedAudio(p Project)error{
 for _,g:=range []EQGain{p.EQBass,p.EQMid,p.EQTreble}{
  if g< -12||g>12{return fmt.Errorf("EQ gain must be between -12 and 12 dB")}
 }
 if p.AudioDenoise!=0&&(p.AudioDenoise<6||p.AudioDenoise>24){return fmt.Errorf("audio denoise must be 0 or 6 to 24 dB")}
 if p.LoudnessLUFS!=0&&(p.LoudnessLUFS< -24||p.LoudnessLUFS> -14){return fmt.Errorf("loudness target must be 0 or -24 to -14 LUFS")}
 if p.Ducking<0||p.Ducking>100{return fmt.Errorf("ducking must be 0 to 100")}
 if p.HasAudioProcessing()&&p.AudioMode!="original"{return fmt.Errorf("audio processing requires original audio mode")}
 if p.Ducking>0&&(p.SoundtrackID==""||p.AudioMode!="original"){return fmt.Errorf("ducking requires original audio and soundtrack")}
 if p.LoudnessLUFS!=0&&!p.HasAudio(){return fmt.Errorf("loudness requires an audio track")}
 if !p.HasAdvancedAudio(){return nil}
 var total,source int64
 for _,c:=range p.Clips{
  total+=c.DurationMS;source+=c.SourceDurationMS()
  if c.DurationMS*int64(p.FPS)%1000!=0{return fmt.Errorf("advanced audio requires whole output frames")}
 }
 if len(p.Clips)>8||total>120000||source>120000{return fmt.Errorf("advanced audio requires at most 8 clips and 120 seconds of source and output")}
 if p.LoudnessLUFS!=0&&p.OutputDurationMS()<400{return fmt.Errorf("loudness normalization requires at least 400 ms")}
 return validateSoundEffects(p)
}
