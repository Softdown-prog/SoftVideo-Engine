package timeline

import "fmt"

type PlaybackSpeed int

func(c Clip) SpeedPercent()int{
 if c.Speed==0{return 100}
 return int(c.Speed)
}
func(c Clip) HasSpeed()bool{return c.SpeedPercent()!=100}
func(c Clip) SourceDurationMS()int64{return c.DurationMS*int64(c.SpeedPercent())/100}

// DurationMS remains output time. Source time is derived before validation
// of the input interval; captions, fades and overlap use output time.
func validateSpeed(p Project)error{
 var sourceTotal,outputTotal int64
 changed:=false
 for i,c:=range p.Clips{
  if c.SpeedPercent()<50||c.SpeedPercent()>200{return fmt.Errorf("invalid playback speed at clip %d",i)}
  if c.DurationMS*int64(c.SpeedPercent())%100!=0{return fmt.Errorf("source duration must be a whole millisecond at clip %d",i)}
  source:=c.SourceDurationMS()
  if source<1||source>3600000-c.StartMS{return fmt.Errorf("invalid source interval at clip %d",i)}
  changed=changed||c.HasSpeed()
  sourceTotal+=source;outputTotal+=c.DurationMS
 }
 if !changed{return nil}
 if sourceTotal>120000||outputTotal>120000||int64(p.Width)*int64(p.Height)>2073600||p.FPS>60{return fmt.Errorf("variable speed requires at most 120 seconds of source and output, and 2073600 pixels")}
 for i,c:=range p.Clips{
  if c.DurationMS*int64(p.FPS)%1000!=0{return fmt.Errorf("variable speed project requires whole output frames at clip %d",i)}
 }
 return nil
}
