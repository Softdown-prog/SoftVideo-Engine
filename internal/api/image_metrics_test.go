package api

import (
 "reflect"
 "testing"
)

func TestMetricTimes(t *testing.T){
 for _,tc:=range []struct{raw string;want []int64}{
  {"at_ms=0",[]int64{0}},{"at_ms=0%2C500%2C1000",[]int64{0,500,1000}},
  {"at_ms=0%2C100%2C200%2C300%2C400%2C500%2C600%2C700",[]int64{0,100,200,300,400,500,600,700}},
 }{
  got,err:=metricTimes(tc.raw);if err!=nil||!reflect.DeepEqual(got,tc.want){t.Fatal(tc,got,err)}
 }
 for _,raw:=range []string{"","at_ms=","at_ms=0&at_ms=1","at_ms=0&foo=1","at_ms=%ZZ","at_ms=0,0","at_ms=2,1","at_ms=-1","at_ms=3600001","at_ms=0,1,2,3,4,5,6,7,8"}{
  if _,err:=metricTimes(raw);err==nil{t.Fatal("accepted",raw)}
 }
}
