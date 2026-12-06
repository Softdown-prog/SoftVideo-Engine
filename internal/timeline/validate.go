package timeline

import (
 "fmt"
 "regexp"
)

var mediaID = regexp.MustCompile("^[A-Za-z0-9_-]{1,128}$")

func Validate(p Project) error {
 if p.Version != 1 { return fmt.Errorf("unsupported project version") }
 if p.Width < 2 || p.Width > 3840 || p.Height < 2 || p.Height > 3840 || p.Width%2 != 0 || p.Height%2 != 0 { return fmt.Errorf("dimensions must be even and between 2 and 3840") }
 if p.FPS < 1 || p.FPS > 60 { return fmt.Errorf("fps must be between 1 and 60") }
 if len(p.Clips) < 1 || len(p.Clips) > 1000 { return fmt.Errorf("project requires 1 to 1000 clips") }
 const maxMS int64 = 3600000
 var duration int64
 for i, c := range p.Clips {
  if !mediaID.MatchString(c.MediaID) || c.StartMS < 0 || c.DurationMS <= 0 || c.StartMS > maxMS || c.DurationMS > maxMS { return fmt.Errorf("invalid clip %d",i) }
  if c.DurationMS > maxMS-duration { return fmt.Errorf("project exceeds one hour") }
  duration += c.DurationMS
 }
 if err:=validateSpeed(p);err!=nil{return err}
 if err:=validateReframe(p);err!=nil{return err}
 if err:=validateEncoding(p);err!=nil{return err}
 if err:=validateColor(p);err!=nil{return err}
 if err:=validateDetail(p);err!=nil{return err}
 if err:=validateStyle(p);err!=nil{return err}
 if err:=validateFrameLayout(p);err!=nil{return err}
 if err:=validateCaptionInsets(p);err!=nil{return err}
 if err:=validateCaptionTypography(p);err!=nil{return err}
 if err:=validateBackground(p);err!=nil{return err}
 if err:=validateOverlay(p);err!=nil{return err}
 if err:=validateAudio(p);err!=nil{return err}
 if err:=validateTransitions(p);err!=nil{return err}
 if err:=validateCrossfade(p);err!=nil{return err}
 if err:=validateAdvancedAudio(p);err!=nil{return err}
 if err:=validateMotion(p);err!=nil{return err}
 if err:=validateCaptions(p);err!=nil{return err}
 return validateCaptionLayout(p)
}
