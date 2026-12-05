package review

import (
 "image"
 "image/color"
 "testing"
)

func TestMeasureImage(t *testing.T){
 img:=image.NewGray(image.Rect(0,0,16,16))
 dark:=measureImage(img,50)
 if dark.DarkPercent!=100||dark.MeanLuma!=0||dark.GradientRMS!=0||dark.LumaStdDev!=0||dark.AtMS!=50{t.Fatal(dark)}
 for y:=0;y<16;y++{for x:=0;x<16;x++{img.SetGray(x,y,color.Gray{Y:255})}}
 white:=measureImage(img,0)
 if white.BrightPercent!=100||white.MeanLuma!=255||white.GradientRMS!=0{t.Fatal(white)}
 for y:=0;y<16;y++{for x:=0;x<8;x++{img.SetGray(x,y,color.Gray{Y:0})}}
 edge:=measureImage(img,0)
 if edge.MeanLuma!=127.5||edge.LumaStdDev!=127.5||edge.DarkPercent!=50||edge.BrightPercent!=50||edge.GradientRMS<=0{t.Fatal(edge)}
 for y:=0;y<16;y++{for x:=0;x<16;x++{img.SetGray(x,y,color.Gray{Y:uint8(x*17)})}}
 ramp:=measureImage(img,0)
 if ramp.GradientRMS>=edge.GradientRMS{t.Fatal("gradient should be lower on ramp",ramp,edge)}
}
