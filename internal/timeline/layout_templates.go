package timeline

type SafeArea struct {
 X int `json:"x"`
 Y int `json:"y"`
 Width int `json:"width"`
 Height int `json:"height"`
}

type CaptionHint struct {
 Position string `json:"position"`
 Size int `json:"size"`
 ExampleText string `json:"example_text"`
}

type LayoutTemplate struct {
 ID string `json:"id"`
 Description string `json:"description"`
 Settings LayoutSettings `json:"settings"`
 SafeArea SafeArea `json:"safe_area"`
 Title CaptionHint `json:"title"`
 CTA CaptionHint `json:"cta"`
 ImagePresetID string `json:"image_preset_id"`
}

// Safe areas are conservative composition guides, not platform-certified
// exclusion zones. No template is applied automatically.
func LayoutTemplates()[]LayoutTemplate{
 return []LayoutTemplate{retroVerticalTemplate(),cinematicVerticalTemplate(),squareGameplayTemplate()}
}
