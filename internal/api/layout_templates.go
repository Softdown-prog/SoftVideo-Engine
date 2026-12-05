package api

import (
 "net/http"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func registerLayoutTemplates(mux *http.ServeMux){
 mux.HandleFunc("GET /v1/presets/layout",func(w http.ResponseWriter,r *http.Request){
  if r.URL.RawQuery!=""{reply(w,400,map[string]string{"error":"unexpected query"});return}
  reply(w,200,map[string]any{"version":1,"templates":timeline.LayoutTemplates(),"safe_area_note":"Advisory layout guides, not official platform guarantees. Review final frames."})
 })
}
