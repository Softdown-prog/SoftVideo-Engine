package render

import (
 "fmt"
 "strings"
 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

const stereoAudio="aresample=48000,aformat=sample_fmts=fltp:channel_layouts=stereo"

func advancedAudioGraph(p timeline.Project)string{
 duration:=seconds(p.OutputDurationMS())
 bounded:=",apad,atrim=duration="+duration
 graph:=[]string{"[0:a:0]"+stereoAudio+",asetpts=PTS-STARTPTS"+bounded+"[base]"}
 inputs:="[base]"
 count,index:=1,1
 if p.SoundtrackID!=""{
  graph=append(graph,fmt.Sprintf("[%d:a:0]%s,asetpts=PTS-STARTPTS,volume=%s%s[music]",index,stereoAudio,gain(p.SoundtrackVolume,25),bounded))
  index++;count++
  if p.Ducking>0{
   graph=append(graph,"[base]asplit=2[voice][key]",fmt.Sprintf("[music][key]sidechaincompress=threshold=0.025:ratio=%.2f:attack=20:release=250[ducked]",1+0.09*float64(p.Ducking)))
   inputs="[voice][ducked]"
  }else{inputs+="[music]"}
 }
 for i,e:=range p.SoundEffects{
  label:=fmt.Sprintf("fx%d",i)
  filter:=fmt.Sprintf("[%d:a:0]%s,atrim=duration=%s,asetpts=PTS-STARTPTS,volume=%s",index,stereoAudio,seconds(e.DurationMS),gain(int(e.Volume),100))
  if e.FadeInMS>0{filter+=",afade=t=in:st=0:d="+seconds(int64(e.FadeInMS))}
  if e.FadeOutMS>0{filter+=",afade=t=out:st="+seconds(e.DurationMS-int64(e.FadeOutMS))+":d="+seconds(int64(e.FadeOutMS))}
  graph=append(graph,fmt.Sprintf("%s,adelay=%d:all=1[%s]",filter,e.AtMS,label))
  inputs+="["+label+"]";index++;count++
 }
 mix:="anull"
 if count>1{mix=fmt.Sprintf("amix=inputs=%d:duration=first:normalize=0",count)}
 if p.LoudnessLUFS!=0{mix+=fmt.Sprintf(",loudnorm=I=%d:TP=-2:LRA=7,aresample=48000",p.LoudnessLUFS)}
 graph=append(graph,inputs+mix+",alimiter=limit=0.95:level=0:latency=1"+bounded+"[a]")
 return strings.Join(graph,";")
}
