package media

import (
 "context"
 "os/exec"
 "path/filepath"
 "testing"
)

func TestFFprobeReal(t *testing.T) {
 for _,name:=range []string{"ffmpeg","ffprobe"} {if _,err:=exec.LookPath(name);err!=nil {t.Skip(name+" not installed")}}
 path:=filepath.Join(t.TempDir(),"source")
 cmd:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","color=c=blue:s=64x64:r=10:d=1","-c:v","mpeg4","-f","mp4",path)
 if b,err:=cmd.CombinedOutput();err!=nil {t.Fatalf("%v: %s",err,b)}
 if _,err:=(FFprobe{}).Probe(context.Background(),path);err!=nil {t.Fatal(err)}
}
