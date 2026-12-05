package timeline

import (
 "fmt"
 "regexp"
)

type OverlayOpacity int

var pngID=regexp.MustCompile("^[a-f0-9]{32}$")

func(p Project) HasOverlay()bool{return p.OverlayID!=""}

func validateOverlay(p Project)error{
 if !p.HasOverlay(){
  if p.OverlayX!=0||p.OverlayY!=0||p.OverlayWidth!=0||p.OverlayHeight!=0||p.OverlayOpacity!=0{return fmt.Errorf("overlay options require overlay_id")}
  return nil
 }
 if !pngID.MatchString(p.OverlayID){return fmt.Errorf("invalid overlay ID")}
 if p.OverlayWidth<2||p.OverlayHeight<2||p.OverlayWidth>1024||p.OverlayHeight>1024||p.OverlayWidth%2!=0||p.OverlayHeight%2!=0{return fmt.Errorf("overlay bounding box must have even dimensions between 2 and 1024")}
 if p.OverlayX<0||p.OverlayY<0||p.OverlayX%2!=0||p.OverlayY%2!=0||p.OverlayX>p.Width-p.OverlayWidth||p.OverlayY>p.Height-p.OverlayHeight{return fmt.Errorf("overlay must fit on canvas at an even position")}
 if p.OverlayOpacity<0||p.OverlayOpacity>100{return fmt.Errorf("overlay opacity must be 0 to 100")}
 var total int64
 for _,c:=range p.Clips{total+=c.DurationMS}
 if int64(p.Width)*int64(p.Height)>2073600||p.FPS>30||total>120000{return fmt.Errorf("overlay requires at most 2073600 pixels, 30 fps and 120 seconds")}
 return nil
}
