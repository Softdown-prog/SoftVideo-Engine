package timeline

import "testing"

func TestStyle(t *testing.T){
 base:=Project{Version:1,Width:1080,Height:1920,FPS:30,Background:"102030",Margin:24,Clips:[]Clip{{MediaID:"x",DurationMS:1000,Caption:"Terrania: 100% — ação",CaptionPosition:"top",CaptionSize:48}}}
 if e:=Validate(base);e!=nil{t.Fatal(e)}
 cases:=[]func(*Project){
 func(p *Project){p.Background="red,drawtext=x"},
 func(p *Project){p.Margin=3},
 func(p *Project){p.Margin=258},
 func(p *Project){p.Clips[0].CaptionPosition="left"},
 func(p *Project){p.Clips[0].CaptionSize=999},
 func(p *Project){p.Clips[0].Caption="bad\x00text"},
 }
 for i,f:=range cases{p:=base;p.Clips=append([]Clip(nil),base.Clips...);f(&p);if Validate(p)==nil{t.Errorf("accepted invalid style %d",i)}}
}
