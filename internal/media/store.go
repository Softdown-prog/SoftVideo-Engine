package media

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "regexp"
)

var (
 ErrTooLarge=errors.New("media exceeds upload limit")
 ErrInvalid=errors.New("unsupported or invalid media")
 ErrBusy=errors.New("another upload is in progress")
 ErrNotFound=errors.New("media not found")
 validID=regexp.MustCompile("^[a-f0-9]{32}$")
)

type Store struct {
 root string
 maxBytes int64
 probe Prober
 slot chan struct{}
}

func NewStore(root string,maxBytes int64,p Prober)(*Store,error) {
 if maxBytes<1||maxBytes>1<<40||p==nil {return nil,errors.New("invalid store configuration")}
 abs,err:=filepath.Abs(root);if err!=nil {return nil,err}
 if err=os.MkdirAll(abs,0700);err!=nil {return nil,err}
 return &Store{root:abs,maxBytes:maxBytes,probe:p,slot:make(chan struct{},1)},nil
}

func (s *Store) Import(ctx context.Context,r io.Reader)(Asset,error) {
 return s.importAsset(ctx,r,s.maxBytes,"")
}

func (s *Store) importAsset(ctx context.Context,r io.Reader,limit int64,kind string)(Asset,error) {
 select {case s.slot<-struct{}{}:defer func(){<-s.slot}();default:return Asset{},ErrBusy}
 var raw [16]byte
 if _,err:=rand.Read(raw[:]);err!=nil {return Asset{},err}
 id:=hex.EncodeToString(raw[:])
 dir,err:=os.MkdirTemp(s.root,".upload-");if err!=nil {return Asset{},err}
 defer os.RemoveAll(dir)
 path:=filepath.Join(dir,"source")
 f,err:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if err!=nil {return Asset{},err}
 n,copyErr:=io.Copy(f,io.LimitReader(r,limit+1))
 closeErr:=f.Close()
 if copyErr!=nil {return Asset{},copyErr}
 if closeErr!=nil {return Asset{},closeErr}
 if n>limit {return Asset{},ErrTooLarge}
 if n==0 {return Asset{},ErrInvalid}
 if err=ctx.Err();err!=nil {return Asset{},err}
 var p json.RawMessage
 if kind==PNGKind{
  p,n,err=normalizePNG(ctx,path);if err!=nil{return Asset{},err}
  if n>limit{return Asset{},ErrTooLarge}
 }else{
  p,err=s.probe.Probe(ctx,path);if err!=nil{return Asset{},ErrInvalid}
 }
 if !json.Valid(p) {return Asset{},ErrInvalid}
 a:=Asset{ID:id,Bytes:n,Probe:p,Kind:kind}
 data,err:=json.Marshal(a);if err!=nil {return Asset{},err}
 if err=os.WriteFile(filepath.Join(dir,"metadata.json"),data,0600);err!=nil {return Asset{},err}
 if err=ctx.Err();err!=nil {return Asset{},err}
 if err=os.Rename(dir,filepath.Join(s.root,id));err!=nil {return Asset{},err}
 return a,nil
}

func (s *Store) Get(id string)(Asset,error) {
 if !validID.MatchString(id) {return Asset{},ErrNotFound}
 data,err:=os.ReadFile(filepath.Join(s.root,id,"metadata.json"))
 if errors.Is(err,os.ErrNotExist) {return Asset{},ErrNotFound}
 if err!=nil {return Asset{},err}
 var a Asset
 err=json.Unmarshal(data,&a)
 return a,err
}
