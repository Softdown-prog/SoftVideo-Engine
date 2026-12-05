package timeline

type Project struct {
 Version int `json:"version"`
 EncodingProfile EncodingProfile `json:"encoding_profile,omitempty"`
 Width int `json:"width"`
 Height int `json:"height"`
 FPS int `json:"fps"`
 Background string `json:"background,omitempty"`
 BackgroundMode BackgroundMode `json:"background_mode,omitempty"`
 BackgroundEnd string `json:"background_end,omitempty"`
 BackgroundBlur BackgroundBlur `json:"background_blur,omitempty"`
 Margin int `json:"margin,omitempty"`
 MarginTop FrameMargin `json:"margin_top,omitempty"`
 MarginRight FrameMargin `json:"margin_right,omitempty"`
 MarginBottom FrameMargin `json:"margin_bottom,omitempty"`
 MarginLeft FrameMargin `json:"margin_left,omitempty"`
 BorderWidth FrameBorder `json:"border_width,omitempty"`
 BorderColor string `json:"border_color,omitempty"`
 AlignX FrameAlignX `json:"align_x,omitempty"`
 AlignY FrameAlignY `json:"align_y,omitempty"`
 CaptionTopInset CaptionInset `json:"caption_top_inset,omitempty"`
 CaptionBottomInset CaptionInset `json:"caption_bottom_inset,omitempty"`
 CaptionLayout CaptionLayout `json:"caption_layout,omitempty"`
 CaptionFont CaptionFont `json:"caption_font,omitempty"`
 CaptionColor CaptionColor `json:"caption_color,omitempty"`
 CaptionStroke CaptionStroke `json:"caption_stroke,omitempty"`
 CaptionStrokeColor CaptionColor `json:"caption_stroke_color,omitempty"`
 CaptionShadowX CaptionShadow `json:"caption_shadow_x,omitempty"`
 CaptionShadowY CaptionShadow `json:"caption_shadow_y,omitempty"`
 CaptionShadowColor CaptionColor `json:"caption_shadow_color,omitempty"`
 CaptionBoxMode CaptionBoxMode `json:"caption_box_mode,omitempty"`
 CaptionBoxColor CaptionColor `json:"caption_box_color,omitempty"`
 CaptionBoxOpacity CaptionBoxOpacity `json:"caption_box_opacity,omitempty"`
 CaptionBoxPadding CaptionBoxPadding `json:"caption_box_padding,omitempty"`
 CaptionAlign CaptionAlign `json:"caption_align,omitempty"`
 AudioMode string `json:"audio_mode,omitempty"`
 OriginalVolume int `json:"original_volume,omitempty"`
 SoundtrackID string `json:"soundtrack_id,omitempty"`
 SoundtrackVolume int `json:"soundtrack_volume,omitempty"`
 OverlayID string `json:"overlay_id,omitempty"`
 OverlayX int `json:"overlay_x,omitempty"`
 OverlayY int `json:"overlay_y,omitempty"`
 OverlayWidth int `json:"overlay_width,omitempty"`
 OverlayHeight int `json:"overlay_height,omitempty"`
 OverlayOpacity OverlayOpacity `json:"overlay_opacity,omitempty"`
 Clips []Clip `json:"clips"`
}

type Clip struct {
 MediaID string `json:"media_id"`
 StartMS int64 `json:"start_ms"`
 DurationMS int64 `json:"duration_ms"`
 Brightness Brightness `json:"brightness,omitempty"`
 Contrast Contrast `json:"contrast,omitempty"`
 Saturation Saturation `json:"saturation,omitempty"`
 Gamma Gamma `json:"gamma,omitempty"`
 Sharpness Sharpness `json:"sharpness,omitempty"`
 Denoise Denoise `json:"denoise,omitempty"`
 ScaleMode ScaleMode `json:"scale_mode,omitempty"`
 Caption string `json:"caption,omitempty"`
 CaptionPosition string `json:"caption_position,omitempty"`
 CaptionSize int `json:"caption_size,omitempty"`
 FadeInMS int64 `json:"fade_in_ms,omitempty"`
 FadeOutMS int64 `json:"fade_out_ms,omitempty"`
 CrossfadeMS int64 `json:"crossfade_ms,omitempty"`
 TransitionKind TransitionKind `json:"transition_kind,omitempty"`
 AudioCurve AudioCurve `json:"audio_curve,omitempty"`
 ZoomFrom int `json:"zoom_from,omitempty"`
 ZoomTo int `json:"zoom_to,omitempty"`
 PanX int `json:"pan_x,omitempty"`
 PanY int `json:"pan_y,omitempty"`
 Captions []TimedCaption `json:"captions,omitempty"`
}
