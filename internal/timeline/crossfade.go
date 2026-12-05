package timeline

import "fmt"

func (p Project) HasCrossfade() bool {
 for _,c:=range p.Clips{if c.CrossfadeMS>0{return true}}
 return false
}

func validateCrossfade(p Project) error {
 var total int64
 for i,c:=range p.Clips{
  total+=c.DurationMS
  if err:=validateAudioCurve(p,c);err!=nil{return fmt.Errorf("clip %d: %w",i,err)}
  if _,err:=c.TransitionKind.XFadeName();err!=nil{return fmt.Errorf("clip %d: %w",i,err)}
  if c.TransitionKind!=""&&c.CrossfadeMS<=0{return fmt.Errorf("transition kind requires positive crossfade at clip %d",i)}
  if c.CrossfadeMS<0||c.CrossfadeMS>10000{return fmt.Errorf("invalid crossfade at clip %d",i)}
  if c.CrossfadeMS>0&&(i==0||c.CrossfadeMS>=c.DurationMS||c.CrossfadeMS>=p.Clips[i-1].DurationMS){return fmt.Errorf("crossfade must be shorter than both adjacent clips")}
  if i+1<len(p.Clips)&&c.CrossfadeMS+p.Clips[i+1].CrossfadeMS>=c.DurationMS{return fmt.Errorf("overlapping crossfades at clip %d",i)}
 }
 if !p.HasCrossfade(){return nil}
 if len(p.Clips)>8||total>120000||int64(p.Width)*int64(p.Height)>2073600{return fmt.Errorf("crossfade requires at most 8 clips, 120 seconds and 2073600 pixels")}
 for i,c:=range p.Clips{
  if c.DurationMS*int64(p.FPS)%1000!=0||c.CrossfadeMS*int64(p.FPS)%1000!=0{return fmt.Errorf("crossfade timeline must align to whole frames at clip %d",i)}
 }
 return validateTransitionBudget(p)
}
