package timeline

type Project struct {
 Version int `json:"version"`
 Width int `json:"width"`
 Height int `json:"height"`
 FPS int `json:"fps"`
 Clips []Clip `json:"clips"`
}

type Clip struct {
 MediaID string `json:"media_id"`
 StartMS int64 `json:"start_ms"`
 DurationMS int64 `json:"duration_ms"`
}
