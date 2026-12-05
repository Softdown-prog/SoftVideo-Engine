package timeline

import "fmt"

type AudioCurve string

const (
 AudioCurveLinear AudioCurve = "linear"
 AudioCurveEqualPower AudioCurve = "equal_power"
 AudioCurveSmooth AudioCurve = "smooth"
)

func AudioCurves()[]string{
 return []string{"",string(AudioCurveLinear),string(AudioCurveEqualPower),string(AudioCurveSmooth)}
}

// FFmpegCurve maps only approved names to fixed filter options.
func(c AudioCurve)FFmpegCurve()(string,error){
 switch c{
 case "",AudioCurveLinear:return "tri",nil
 case AudioCurveEqualPower:return "qsin",nil
 case AudioCurveSmooth:return "hsin",nil
 default:return "",fmt.Errorf("unsupported audio transition curve")
 }
}

func validateAudioCurve(p Project,c Clip)error{
 if _,err:=c.AudioCurve.FFmpegCurve();err!=nil{return err}
 if c.AudioCurve!=""&&(c.CrossfadeMS<=0||p.AudioMode!="original"){
  return fmt.Errorf("audio curve requires positive crossfade and original audio mode")
 }
 return nil
}
