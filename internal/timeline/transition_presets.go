package timeline

// Presets are materialized by the caller rather than resolved during render.
type TransitionPreset struct {
 ID string `json:"id"`
 Description string `json:"description"`
 CrossfadeMS int64 `json:"crossfade_ms"`
 AudioCurve AudioCurve `json:"audio_curve"`
}

func TransitionPresets()[]TransitionPreset{
 return []TransitionPreset{
  {"quick","Fast transition for dynamic editing.",200,AudioCurveLinear},
  {"smooth","Balanced transition for general editing.",400,AudioCurveEqualPower},
  {"cinematic","Longer transition with eased audio gain.",800,AudioCurveSmooth},
 }
}
