package api

import (
 "strings"
 "testing"
)
func TestComparisonQuery(t *testing.T){
 id:=strings.Repeat("a",32)
 raw:="other_id="+id+"&at_ms=0,500"
 other,times,edge,err:=comparisonQuery(raw)
 if err!=nil||other!=id||len(times)!=2||edge!=320{t.Fatal(other,times,edge,err)}
 for _,bad:=range []string{"",raw+"&at_ms=1",raw+"&max_edge=321",raw+"&url=x","other_id=../x&at_ms=0","other_id="+id+"&at_ms=0,1,2,3,4",raw+"&x=%ZZ"}{
  if _,_,_,err:=comparisonQuery(bad);err==nil{t.Fatal("accepted",bad)}
 }
}
