package subtitles

import (
 "fmt"
 "strconv"
 "strings"
)
func digits(s string)bool{
 if s==""{return false}
 for _,r:=range s{if r<'0'||r>'9'{return false}}
 return true
}
func timestamp(format,s string)(int64,error){
 bad:=fmt.Errorf("invalid subtitle timestamp")
 sep:=",";if format=="vtt"{sep="."}
 parts:=strings.Split(s,sep)
 if len(parts)!=2||len(parts[1])!=3||!digits(parts[1]){return 0,bad}
 hms:=strings.Split(parts[0],":")
 if format=="vtt"&&len(hms)==2{hms=append([]string{"00"},hms...)}
 if len(hms)!=3{return 0,bad}
 vals:=make([]int64,3)
 for i,v:=range hms{
  if len(v)!=2||!digits(v){return 0,bad}
  vals[i],_=strconv.ParseInt(v,10,64)
 }
 ms,_:=strconv.ParseInt(parts[1],10,64)
 if vals[0]>1||vals[1]>59||vals[2]>59{return 0,bad}
 total:=vals[0]*3600000+vals[1]*60000+vals[2]*1000+ms
 if total>3600000{return 0,bad}
 return total,nil
}
