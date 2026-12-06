package timeline

type ExportSettings struct{
 Width int `json:"width"`
 Height int `json:"height"`
 FPS int `json:"fps"`
 EncodingProfile EncodingProfile `json:"encoding_profile"`
}
type ExportPreset struct{
 ID string `json:"id"`
 Aspect string `json:"aspect"`
 Settings ExportSettings `json:"settings"`
}
func ExportPresets()[]ExportPreset{
 return []ExportPreset{
  {"vertical_720","9:16",ExportSettings{720,1280,30,EncodingStandard}},
  {"vertical_1080","9:16",ExportSettings{1080,1920,30,EncodingHigh}},
  {"landscape_720","16:9",ExportSettings{1280,720,30,EncodingStandard}},
  {"landscape_1080","16:9",ExportSettings{1920,1080,30,EncodingHigh}},
  {"square_720","1:1",ExportSettings{720,720,30,EncodingStandard}},
  {"square_1080","1:1",ExportSettings{1080,1080,30,EncodingHigh}},
 }
}
func(s ExportSettings)Apply(p Project)Project{
 p.Width,p.Height,p.FPS,p.EncodingProfile=s.Width,s.Height,s.FPS,s.EncodingProfile
 return p
}
