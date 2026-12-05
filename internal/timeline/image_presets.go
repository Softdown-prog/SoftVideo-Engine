package timeline

// ImageSettings is a complete set of clip image adjustments, including
// explicit zeroes so applying a preset can also reset previous adjustments.
type ImageSettings struct {
 Brightness Brightness `json:"brightness"`
 Contrast Contrast `json:"contrast"`
 Saturation Saturation `json:"saturation"`
 Gamma Gamma `json:"gamma"`
 Sharpness Sharpness `json:"sharpness"`
 Denoise Denoise `json:"denoise"`
 ScaleMode ScaleMode `json:"scale_mode"`
}

type ImagePreset struct {
 ID string `json:"id"`
 Description string `json:"description"`
 Settings ImageSettings `json:"settings"`
}

func ImagePresets()[]ImagePreset{
 return []ImagePreset{
  {"neutral","Reset all image adjustments; preserve legacy scaling.",ImageSettings{}},
  {"pixel_art","Nearest-neighbor scaling with no color or detail filters; no animated zoom.",ImageSettings{ScaleMode:ScaleNearest}},
  {"gameplay","Moderate color and edge enhancement for non-pixel-art gameplay.",ImageSettings{Contrast:6,Saturation:8,Sharpness:20,ScaleMode:ScaleBicubic}},
  {"live_video","Conservative cleanup for real-world footage.",ImageSettings{Denoise:25,Sharpness:15,ScaleMode:ScaleLanczos}},
  {"cinematic","Subtle contrast, reduced saturation and lifted midtones.",ImageSettings{Contrast:12,Saturation:-12,Gamma:5,ScaleMode:ScaleBicubic}},
 }
}

// Apply replaces image settings only. Timeline timing, captions, audio and
// motion remain unchanged. The resulting project must still be validated.
func(s ImageSettings) Apply(c Clip)Clip{
 c.Brightness,c.Contrast,c.Saturation,c.Gamma=s.Brightness,s.Contrast,s.Saturation,s.Gamma
 c.Sharpness,c.Denoise,c.ScaleMode=s.Sharpness,s.Denoise,s.ScaleMode
 return c
}
