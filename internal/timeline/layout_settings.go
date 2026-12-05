package timeline

// LayoutSettings is a materialized project composition fragment, not a preset
// reference. Explicit zeroes reset previous layout choices on application.
type LayoutSettings struct {
 Width int `json:"width"`
 Height int `json:"height"`
 FPS int `json:"fps"`
 EncodingProfile EncodingProfile `json:"encoding_profile"`
 Background string `json:"background"`
 BackgroundMode BackgroundMode `json:"background_mode"`
 BackgroundEnd string `json:"background_end"`
 BackgroundBlur BackgroundBlur `json:"background_blur"`
 Margin int `json:"margin"`
 MarginTop FrameMargin `json:"margin_top"`
 MarginRight FrameMargin `json:"margin_right"`
 MarginBottom FrameMargin `json:"margin_bottom"`
 MarginLeft FrameMargin `json:"margin_left"`
 BorderWidth FrameBorder `json:"border_width"`
 BorderColor string `json:"border_color"`
 AlignX FrameAlignX `json:"align_x"`
 AlignY FrameAlignY `json:"align_y"`
 CaptionTopInset CaptionInset `json:"caption_top_inset"`
 CaptionBottomInset CaptionInset `json:"caption_bottom_inset"`
}

// Apply changes only the listed composition fields. The caller must validate
// the resulting project, especially existing overlays and frame alignment.
func(s LayoutSettings)Apply(p Project)Project{
 p.Width=s.Width
 p.Height=s.Height
 p.FPS=s.FPS
 p.EncodingProfile=s.EncodingProfile
 p.Background=s.Background
 p.BackgroundMode=s.BackgroundMode
 p.BackgroundEnd=s.BackgroundEnd
 p.BackgroundBlur=s.BackgroundBlur
 p.Margin=s.Margin
 p.MarginTop=s.MarginTop
 p.MarginRight=s.MarginRight
 p.MarginBottom=s.MarginBottom
 p.MarginLeft=s.MarginLeft
 p.BorderWidth=s.BorderWidth
 p.BorderColor=s.BorderColor
 p.AlignX=s.AlignX
 p.AlignY=s.AlignY
 p.CaptionTopInset=s.CaptionTopInset
 p.CaptionBottomInset=s.CaptionBottomInset
 return p
}
