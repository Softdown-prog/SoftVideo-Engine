package timeline

import "fmt"

type EncodingProfile string

const (
 EncodingEconomy EncodingProfile = "economy"
 EncodingStandard EncodingProfile = "standard"
 EncodingHigh EncodingProfile = "high"
)

func EncodingProfiles() []string {
 return []string{"",string(EncodingEconomy),string(EncodingStandard),string(EncodingHigh)}
}

func validateEncoding(p Project) error {
 switch p.EncodingProfile {
 case "",EncodingEconomy,EncodingStandard:
  return nil
 case EncodingHigh:
  if int64(p.Width)*int64(p.Height)>2073600 {
   return fmt.Errorf("high encoding profile supports up to 2073600 pixels")
  }
  return nil
 default:
  return fmt.Errorf("unsupported encoding profile")
 }
}
