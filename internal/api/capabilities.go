package api

import (
 "net/http"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func registerCapabilities(mux *http.ServeMux,mediaEnabled,rendering bool){
 mux.HandleFunc("GET /v1/presets/export",func(w http.ResponseWriter,r *http.Request){
  if r.URL.RawQuery!=""{reply(w,400,map[string]string{"error":"unexpected query"});return}
  reply(w,200,map[string]any{"version":1,"presets":timeline.ExportPresets()})
 })
 mux.HandleFunc("GET /v1/capabilities",func(w http.ResponseWriter,r *http.Request){
  if r.URL.RawQuery!=""{reply(w,400,map[string]string{"error":"unexpected query"});return}
  w.Header().Set("Cache-Control","no-store")
  example:=timeline.ExportPresets()[0].Settings.Apply(timeline.Project{Version:1,Clips:[]timeline.Clip{{MediaID:"REPLACE_WITH_IMPORTED_VIDEO_ID",DurationMS:3000}}})
  reply(w,200,map[string]any{
   "version":1,"project_version":1,"media_enabled":mediaEnabled,"rendering_enabled":rendering,
   "container":"mp4","video_codec":"h264","audio_codec":"aac (optional)",
   "catalogs":map[string]string{"export":"/v1/presets/export","image":"/v1/presets/image","transition":"/v1/presets/transition","layout":"/v1/presets/layout"},
   "features":[]string{"trim","concat","speed","crop","motion","image_adjustments","crossfade","frame_layout","background","png_overlay","caption_typography","timed_captions","subtitle_parse","audio_processing","sound_effects","frame_review","image_metrics","quality_report","comparison_sheet","preview"},
   "encoding_profiles":timeline.EncodingProfiles(),"transition_kinds":timeline.TransitionKinds(),"caption_fonts":timeline.CaptionFonts(),
   "limits":map[string]any{"max_dimension":3840,"max_fps":60,"max_clips":1000,"max_timeline_ms":3600000,"advanced_pixels":2073600,"advanced_audio_max_clips":8,"advanced_audio_max_ms":120000,"max_sound_effects":timeline.MaxSoundEffects,"max_comparison_samples":4},
   "notes":[]string{"Limits depend on combined features; always validate the complete project.","Feature catalog is not a hardware benchmark or a guarantee of installed FFmpeg capabilities.","Transcription is experimental and operator-only; not available via REST/MCP.","Use imported media IDs, not arbitrary paths or URLs.","Compare equivalent scenes; inspect frames and metrics without treating them as automatic quality scores."},
   "example_project":example,
  })
 })
}
