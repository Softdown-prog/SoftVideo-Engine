package timeline

import "fmt"

func (p Project) HasAudio() bool {
 return p.AudioMode=="original" || p.SoundtrackID!="" || len(p.SoundEffects)>0
}

func validateAudio(p Project) error {
 switch p.AudioMode {case "", "mute", "original":default:return fmt.Errorf("invalid audio mode")}
 if p.OriginalVolume<0||p.OriginalVolume>200{return fmt.Errorf("original volume must be 0 to 200")}
 if p.SoundtrackVolume<0||p.SoundtrackVolume>200{return fmt.Errorf("soundtrack volume must be 0 to 200")}
 if p.SoundtrackID!=""&&!mediaID.MatchString(p.SoundtrackID){return fmt.Errorf("invalid soundtrack media ID")}
 if p.SoundtrackID==""&&p.SoundtrackVolume!=0{return fmt.Errorf("soundtrack volume requires soundtrack ID")}
 return nil
}
