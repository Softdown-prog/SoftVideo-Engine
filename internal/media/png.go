package media

import (
 "bytes"
 "context"
 "encoding/json"
 "image"
 "image/draw"
 "image/png"
 "io"
 "os"
)

const MaxPNGBytes int64 = 8<<20
const MaxPNGDimension = 1024
const PNGKind = "png"

// Decode and normalize to a bounded 8-bit RGBA PNG; discard ancillary chunks
// and trailing data before allowing FFmpeg to consume the image.
func normalizePNG(ctx context.Context,path string)(json.RawMessage,int64,error){
 f,err:=os.Open(path);if err!=nil{return nil,0,err}
 defer f.Close()
 cfg,err:=png.DecodeConfig(f)
 if err!=nil||cfg.Width<1||cfg.Height<1||cfg.Width>MaxPNGDimension||cfg.Height>MaxPNGDimension{return nil,0,ErrInvalid}
 if _,err=f.Seek(0,io.SeekStart);err!=nil{return nil,0,err}
 img,err:=png.Decode(f);if err!=nil{return nil,0,ErrInvalid}
 if img.Bounds().Dx()!=cfg.Width||img.Bounds().Dy()!=cfg.Height{return nil,0,ErrInvalid}
 if err=ctx.Err();err!=nil{return nil,0,err}
 normalized:=image.NewNRGBA(image.Rect(0,0,cfg.Width,cfg.Height))
 draw.Draw(normalized,normalized.Bounds(),img,img.Bounds().Min,draw.Src)
 var data bytes.Buffer
 if err=png.Encode(&data,normalized);err!=nil{return nil,0,err}
 if int64(data.Len())>MaxPNGBytes{return nil,0,ErrTooLarge}
 if err=ctx.Err();err!=nil{return nil,0,err}
 if err=os.WriteFile(path,data.Bytes(),0600);err!=nil{return nil,0,err}
 meta,err:=json.Marshal(map[string]any{"width":cfg.Width,"height":cfg.Height,"format":"png"})
 return meta,int64(data.Len()),err
}

func(s *Store) ImportPNG(ctx context.Context,r io.Reader)(Asset,error){
 return s.importAsset(ctx,r,min(s.maxBytes,MaxPNGBytes),PNGKind)
}
