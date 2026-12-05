package timeline

import (
 "fmt"
 "regexp"
 "unicode"
 "unicode/utf8"
)

var colorHex = regexp.MustCompile("^[0-9a-fA-F]{6}$")

// Empty fields preserve the original v1 rendering behavior.
func validateStyle(p Project) error {
 if p.Background != "" && !colorHex.MatchString(p.Background) { return fmt.Errorf("background must be six hexadecimal digits") }
 if p.Margin < 0 || p.Margin%2 != 0 || p.Margin > 256 || p.Width-2*p.Margin < 2 || p.Height-2*p.Margin < 2 { return fmt.Errorf("invalid frame margin") }
 for i,c:=range p.Clips {
  if !utf8.ValidString(c.Caption) || utf8.RuneCountInString(c.Caption)>200 {return fmt.Errorf("invalid caption length at clip %d",i)}
  for _,r:=range c.Caption {if unicode.IsControl(r){return fmt.Errorf("invalid caption character at clip %d",i)}}
  if c.CaptionPosition!="" && c.CaptionPosition!="top" && c.CaptionPosition!="bottom" {return fmt.Errorf("invalid caption position at clip %d",i)}
  if c.CaptionSize!=0 && (c.CaptionSize<8 || c.CaptionSize>128 || c.CaptionSize>p.Height/3) {return fmt.Errorf("invalid caption size at clip %d",i)}
 }
 return nil
}
