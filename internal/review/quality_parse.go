package review

import (
 "math"
 "regexp"
 "sort"
 "strconv"
 "strings"
)

var filterLine=regexp.MustCompile("^\\[(Parsed_)?(blackdetect|freezedetect|silencedetect)(_| @)")
var event=regexp.MustCompile("(black_start|black_end|freeze_start|freeze_end|silence_start|silence_end):[ \\t]*(-?[0-9]+(\\.[0-9]+)?([eE][+-]?[0-9]+)?)")

func parseQuality(logs string,videoEnd,audioEnd int64,hasAudio bool)[]Interval{
 out:=make([]Interval,0)
 open:=map[string]int64{}
 ends:=map[string]int64{"black":videoEnd,"freeze":videoEnd,"silence":audioEnd}
 add:=func(kind string,start,end int64,inferred bool){
  end=min(end,ends[kind]);start=max(0,start)
  if end>start{out=append(out,Interval{Kind:kind,StartMS:start,EndMS:end,EndInferred:inferred})}
 }
 for _,line:=range strings.Split(logs,"\n"){
  prefix:=filterLine.FindStringSubmatch(line)
  if len(prefix)==0{continue}
  for _,m:=range event.FindAllStringSubmatch(line,-1){
   kind,phase,_:=strings.Cut(m[1],"_")
   if prefix[2]!=map[string]string{"black":"blackdetect","freeze":"freezedetect","silence":"silencedetect"}[kind]||kind=="silence"&&!hasAudio{continue}
   v,err:=strconv.ParseFloat(m[2],64)
   if err!=nil||math.IsNaN(v)||math.IsInf(v,0)||v< -1||v>86400{continue}
   at:=int64(math.Round(v*1000))
   if phase=="start"{open[kind]=at}else if start,ok:=open[kind];ok{add(kind,start,at,false);delete(open,kind)}
  }
 }
 for kind,start:=range open{add(kind,start,ends[kind],true)}
 sort.Slice(out,func(i,j int)bool{if out[i].StartMS!=out[j].StartMS{return out[i].StartMS<out[j].StartMS};if out[i].Kind!=out[j].Kind{return out[i].Kind<out[j].Kind};return out[i].EndMS<out[j].EndMS})
 return out
}
