package subtitles

import (
 "fmt"
 "strings"
 "unicode"
 "unicode/utf8"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

const MaxBytes=65536

// Parse a strict plain-text subset of SRT and WebVTT. Timings are clip-local;
// reject settings, markup, overlapping cues, and oversized results.
func Parse(format,input string)([]timeline.TimedCaption,error){
 if len(input)>MaxBytes||!utf8.ValidString(input){return nil,fmt.Errorf("invalid subtitle input")}
 input=strings.TrimPrefix(strings.ReplaceAll(input,"\r\n","\n"),"\ufeff")
 if strings.ContainsRune(input,'\r'){return nil,fmt.Errorf("invalid line endings")}
 lines:=strings.Split(strings.TrimSpace(input),"\n")
 switch format{
 case "vtt":if len(lines)<2||lines[0]!="WEBVTT"{return nil,fmt.Errorf("missing WEBVTT header")};lines=lines[1:]
 case "srt":
 default:return nil,fmt.Errorf("unsupported subtitle format")
 }
 var cues []timeline.TimedCaption
 for i:=0;i<len(lines);{
  if strings.TrimSpace(lines[i])==""{i++;continue}
  if len(cues)>=16{return nil,fmt.Errorf("at most 16 cues per clip")}
  if !strings.Contains(lines[i]," --> "){
   if format=="srt"{if !digits(lines[i]){return nil,fmt.Errorf("invalid SRT cue number")}}else if strings.ContainsAny(lines[i],"<>"){return nil,fmt.Errorf("invalid cue identifier")}
   i++
  }
  if i>=len(lines){return nil,fmt.Errorf("missing cue timing")}
  pair:=strings.Split(lines[i]," --> ");i++
  if len(pair)!=2{return nil,fmt.Errorf("invalid timing")}
  start,err:=timestamp(format,pair[0]);if err!=nil{return nil,err}
  end,err:=timestamp(format,pair[1]);if err!=nil{return nil,err}
  if end<=start||(len(cues)>0&&start<cues[len(cues)-1].EndMS){return nil,fmt.Errorf("invalid or overlapping cue")}
  var body []string
  for i<len(lines)&&strings.TrimSpace(lines[i])!=""{body=append(body,lines[i]);i++}
  text:=strings.Join(body,"\n")
  if len(body)==0||len(body)>3||utf8.RuneCountInString(text)>200||strings.ContainsAny(text,"<>"){return nil,fmt.Errorf("invalid plain-text cue")}
  for _,r:=range text{if unicode.IsControl(r)&&r!='\n'{return nil,fmt.Errorf("invalid cue character")}}
  cues=append(cues,timeline.TimedCaption{Text:text,StartMS:start,EndMS:end,Position:"bottom"})
 }
 if len(cues)==0{return nil,fmt.Errorf("no cues")}
 return cues,nil
}
