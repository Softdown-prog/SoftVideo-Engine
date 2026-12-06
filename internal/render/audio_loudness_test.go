package render

import (
 "fmt"
 "strconv"
 "strings"
)
func integratedLUFS(log string)(float64,error){
 lines:=strings.Split(log,"\n")
 for i:=len(lines)-1;i>=0;i--{
  f:=strings.Fields(lines[i])
  if len(f)==3&&f[0]=="I:"&&f[2]=="LUFS"{return strconv.ParseFloat(f[1],64)}
 }
 return 0,fmt.Errorf("missing integrated loudness")
}
