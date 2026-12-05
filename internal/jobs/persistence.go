package jobs

import (
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "regexp"
)

var validID = regexp.MustCompile("^[a-f0-9]{32}$")

func (q *Queue) save(j Job) error {
 data,err:=json.Marshal(j);if err!=nil{return err}
 dir:=filepath.Join(q.root,j.ID)
 if err=os.MkdirAll(dir,0700);err!=nil{return err}
 f,err:=os.CreateTemp(dir,".state-");if err!=nil{return err}
 defer os.Remove(f.Name())
 _,err=f.Write(data)
 if err==nil{err=f.Sync()}
 closeErr:=f.Close()
 if err!=nil{return err}
 if closeErr!=nil{return closeErr}
 return os.Rename(f.Name(),filepath.Join(dir,"job.json"))
}

func (q *Queue) load() error {
 entries,err:=os.ReadDir(q.root);if err!=nil{return err}
 for _,e:=range entries{
  if !e.IsDir()||!validID.MatchString(e.Name()){continue}
  dir:=filepath.Join(q.root,e.Name())
  data,err:=os.ReadFile(filepath.Join(dir,"job.json"))
  if os.IsNotExist(err){continue}
  if err!=nil{return err}
  var j Job
  if err=json.Unmarshal(data,&j);err!=nil{return err}
  if j.ID!=e.Name(){return fmt.Errorf("job ID mismatch")}
  switch j.Status{
  case Queued, Succeeded, Failed, Cancelled:
  case Running:
   j.Status=Failed;j.Error="interrupted by restart";j.UpdatedAt=q.now()
   if err=q.save(j);err!=nil{return err}
  default:return fmt.Errorf("unknown job status")
  }
  if j.Status!=Succeeded{if err=os.Remove(filepath.Join(dir,"output.mp4"));err!=nil&&!os.IsNotExist(err){return err}}
  q.jobs[j.ID]=j
 }
 return nil
}
