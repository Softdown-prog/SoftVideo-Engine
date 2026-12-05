package timeline

import "fmt"

type CaptionFade int64

func validateCaptionAnimation(p Project,a TimedCaption)error{
 in,out:=int64(a.FadeInMS),int64(a.FadeOutMS)
 if in<0||out<0||in>2000||out>2000||in+out>a.EndMS-a.StartMS{return fmt.Errorf("invalid caption fade duration")}
 if (in>0||out>0)&&p.CaptionBoxMode!="none"{return fmt.Errorf("caption fades require caption_box_mode none")}
 if a.Color!=""&&!colorHex.MatchString(string(a.Color)){return fmt.Errorf("invalid cue color")}
 return nil
}
