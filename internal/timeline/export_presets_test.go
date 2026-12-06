package timeline

import "testing"

func TestExportPresets(t *testing.T){
 presets:=ExportPresets()
 if len(presets)!=6{t.Fatal(len(presets))}
 seen:=map[string]bool{}
 for _,s:=range presets{
  if seen[s.ID]||s.ID==""{t.Fatal(s.ID)};seen[s.ID]=true
  p:=s.Settings.Apply(Project{Version:1,Clips:[]Clip{{MediaID:"demo",DurationMS:1000}}})
  if err:=Validate(p);err!=nil{t.Fatal(s.ID,err)}
  if p.Width*p.Height>2073600||p.FPS!=30{t.Fatal(p)}
  switch s.Aspect{
  case "9:16":if p.Width*16!=p.Height*9{t.Fatal(s)}
  case "16:9":if p.Width*9!=p.Height*16{t.Fatal(s)}
  case "1:1":if p.Width!=p.Height{t.Fatal(s)}
  default:t.Fatal(s)
  }
 }
 presets[0].Settings.Width=2
 if ExportPresets()[0].Settings.Width!=720{t.Fatal("mutable catalog")}
}
