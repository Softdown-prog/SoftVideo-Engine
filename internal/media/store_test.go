package media

import (
 "context"
 "encoding/json"
 "errors"
 "os"
 "strings"
 "testing"
)

type fakeProbe struct { fail bool }
func (p fakeProbe) Probe(_ context.Context,path string)(json.RawMessage,error) {
 if p.fail {return nil,errors.New("bad media")}
 if _,err:=os.Stat(path);err!=nil {return nil,err}
 return json.RawMessage(`{"streams":[{"codec_type":"video"}]}`),nil
}
func TestImport(t *testing.T) {
 root:=t.TempDir()
 s,err:=NewStore(root,5,fakeProbe{});if err!=nil {t.Fatal(err)}
 a,err:=s.Import(context.Background(),strings.NewReader("12345"));if err!=nil {t.Fatal(err)}
 if a.Bytes!=5||len(a.ID)!=32 {t.Fatal(a)}
 restarted,err:=NewStore(root,5,fakeProbe{});if err!=nil {t.Fatal(err)}
 b,err:=restarted.Get(a.ID);if err!=nil||b.Bytes!=5 {t.Fatal(b,err)}
 for _,tc:=range []struct{body string;want error}{{"123456",ErrTooLarge},{"",ErrInvalid}} {
  _,err=s.Import(context.Background(),strings.NewReader(tc.body))
  if !errors.Is(err,tc.want) {t.Fatal(err)}
 }
 if _,err=s.Get("../secret");!errors.Is(err,ErrNotFound) {t.Fatal(err)}
 bad,_:=NewStore(root,5,fakeProbe{true})
 if _,err=bad.Import(context.Background(),strings.NewReader("123"));!errors.Is(err,ErrInvalid) {t.Fatal(err)}
 entries,err:=os.ReadDir(root);if err!=nil||len(entries)!=1 {t.Fatal(entries,err)}
}
