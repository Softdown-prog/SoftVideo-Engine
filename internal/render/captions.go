package render

import (
 "fmt"
 "os"
 "path/filepath"
 "strings"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

func timedCaptionName(base string,i int)string{
 return fmt.Sprintf("%s-cue-%02d.txt",strings.TrimSuffix(filepath.Base(base),".txt"),i)
}

func writeTimedCaptions(dir,base string,c timeline.Clip)error{
 for i,a:=range c.Captions{
  if err:=os.WriteFile(filepath.Join(dir,timedCaptionName(base,i)),[]byte(a.Text),0600);err!=nil{return err}
 }
 return nil
}

func captionFilter(p timeline.Project,position string,size int,filename string)string{
 if size==0{size=max(1,min(p.Width,p.Height)/16)}
 y:="'max(0,h-th-h*0.05)'"
 if p.CaptionBottomInset>0{y=fmt.Sprintf("'max(0,h-th-%d)'",p.CaptionBottomInset)}
 if position=="top"{
  y="h*0.05"
  if p.CaptionTopInset>0{y=fmt.Sprintf("%d",p.CaptionTopInset)}
 }
 // Only generated filenames and validated numeric fields enter the filter.
 return fmt.Sprintf(",drawtext=font=DejaVu Sans:textfile=%s:expansion=none:fontcolor=white:fontsize=%d:box=1:boxcolor=black@0.65:boxborderw=4:x=(w-tw)/2:y=%s",filepath.Base(filename),size,y)
}

func timedCaptionFilters(p timeline.Project,c timeline.Clip,base string)string{
 var b strings.Builder
 for i,a:=range c.Captions{
  b.WriteString(captionFilter(p,a.Position,a.Size,timedCaptionName(base,i)))
  fmt.Fprintf(&b,":enable='gte(t,%.3f)*lt(t,%.3f)'",float64(a.StartMS)/1000,float64(a.EndMS)/1000)
 }
 return b.String()
}
