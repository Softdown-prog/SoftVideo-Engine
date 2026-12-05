package media

import "encoding/json"

type Asset struct {
 ID string `json:"id"`
 Bytes int64 `json:"bytes"`
 Kind string `json:"kind,omitempty"`
 Probe json.RawMessage `json:"probe"`
}
