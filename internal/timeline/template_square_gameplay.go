package timeline

func squareGameplayTemplate()LayoutTemplate{
 return LayoutTemplate{
  ID:"square_gameplay_1080",Description:"Square feed composition with a dark frame and reserved title and CTA regions.",
  Settings:LayoutSettings{Width:1080,Height:1080,FPS:30,EncodingProfile:EncodingStandard,Background:"18252C",BackgroundMode:BackgroundSolid,MarginLeft:80,MarginRight:80,MarginTop:220,MarginBottom:260,BorderWidth:4,BorderColor:"617689",CaptionTopInset:100,CaptionBottomInset:120},
  SafeArea:SafeArea{X:64,Y:64,Width:952,Height:936},
  Title:CaptionHint{Position:"top",Size:48,ExampleText:"SEU JOGO"},
  CTA:CaptionHint{Position:"bottom",Size:36,ExampleText:"Experimente agora"},
  ImagePresetID:"gameplay",
 }
}
