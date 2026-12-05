package timeline

func retroVerticalTemplate()LayoutTemplate{
 return LayoutTemplate{
  ID:"vertical_retro_720",Description:"Vertical retro gameplay, solid background and room for a short title and call to action.",
  Settings:LayoutSettings{Width:720,Height:1280,FPS:30,EncodingProfile:EncodingStandard,Background:"14202c",BackgroundMode:BackgroundSolid,MarginLeft:88,MarginRight:88,MarginTop:276,MarginBottom:430,BorderWidth:4,BorderColor:"B99752",CaptionTopInset:170,CaptionBottomInset:304},
  SafeArea:SafeArea{X:80,Y:144,Width:560,Height:880},
  Title:CaptionHint{Position:"top",Size:32,ExampleText:"TERRANIA"},
  CTA:CaptionHint{Position:"bottom",Size:24,ExampleText:"Jogue no navegador"},
  ImagePresetID:"pixel_art",
 }
}
