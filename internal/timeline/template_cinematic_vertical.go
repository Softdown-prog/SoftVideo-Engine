package timeline

func cinematicVerticalTemplate()LayoutTemplate{
 return LayoutTemplate{
  ID:"vertical_cinematic_1080",Description:"Vertical Full HD trailer with a dark gradient and gold frame.",
  Settings:LayoutSettings{Width:1080,Height:1920,FPS:30,EncodingProfile:EncodingHigh,Background:"142035",BackgroundMode:BackgroundGradient,BackgroundEnd:"3C244B",MarginLeft:132,MarginRight:132,MarginTop:414,MarginBottom:644,BorderWidth:6,BorderColor:"B99752",CaptionTopInset:254,CaptionBottomInset:456},
  SafeArea:SafeArea{X:120,Y:216,Width:840,Height:1320},
  Title:CaptionHint{Position:"top",Size:48,ExampleText:"SEU PRÓXIMO RPG"},
  CTA:CaptionHint{Position:"bottom",Size:36,ExampleText:"Jogue agora"},
  ImagePresetID:"cinematic",
 }
}
