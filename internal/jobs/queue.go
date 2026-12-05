package jobs

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "sync"
 "time"

 "github.com/Softdown-prog/SoftVideo-Engine/internal/timeline"
)

type Renderer interface {Render(context.Context,timeline.Project,string) error}
type Queue struct {
 mu sync.Mutex
 root string
 renderer Renderer
 jobs map[string]Job
 wake chan struct{}
 done chan struct{}
 ctx context.Context
 stop context.CancelFunc
 activeID string
 activeCancel context.CancelFunc
 closed bool
}

func New(root string,r Renderer)(*Queue,error){
 if r==nil{return nil,fmt.Errorf("renderer required")}
 abs,err:=filepath.Abs(root);if err!=nil{return nil,err}
 if err=os.MkdirAll(abs,0700);err!=nil{return nil,err}
 ctx,stop:=context.WithCancel(context.Background())
 q:=&Queue{root:abs,renderer:r,jobs:make(map[string]Job),wake:make(chan struct{},1),done:make(chan struct{}),ctx:ctx,stop:stop}
 if err=q.load();err!=nil{stop();return nil,err}
 go q.worker()
 q.notify()
 return q,nil
}

func(q *Queue) now()time.Time{return time.Now().UTC()}
func(q *Queue) notify(){select{case q.wake<-struct{}{}:default:}}
func(q *Queue) Close(){
 q.mu.Lock()
 q.closed=true;q.stop()
 q.mu.Unlock()
 <-q.done
}

func(q *Queue) Submit(p timeline.Project)(Job,error){
 if err:=timeline.Validate(p);err!=nil{return Job{},fmt.Errorf("%w: %v",ErrInvalid,err)}
 p.Clips=append([]timeline.Clip(nil),p.Clips...)
 q.mu.Lock();defer q.mu.Unlock()
 if q.closed{return Job{},ErrClosed}
 active:=0
 for _,j:=range q.jobs{if j.Status==Queued||j.Status==Running{active++}}
 if active>=16||len(q.jobs)>=128{return Job{},ErrFull}
 var id [16]byte
 if _,err:=rand.Read(id[:]);err!=nil{return Job{},err}
 now:=q.now()
 j:=Job{ID:hex.EncodeToString(id[:]),Status:Queued,Project:p,CreatedAt:now,UpdatedAt:now}
 if err:=q.save(j);err!=nil{return Job{},err}
 q.jobs[j.ID]=j;q.notify()
 return clone(j),nil
}

func clone(j Job)Job{j.Project.Clips=append([]timeline.Clip(nil),j.Project.Clips...);return j}
func(q *Queue) Get(id string)(Job,error){
 q.mu.Lock();defer q.mu.Unlock()
 j,ok:=q.jobs[id];if !ok{return Job{},ErrNotFound};return clone(j),nil
}

func(q *Queue) Cancel(id string)(Job,error){
 q.mu.Lock();defer q.mu.Unlock()
 j,ok:=q.jobs[id];if !ok{return Job{},ErrNotFound}
 if j.Status==Cancelled{return clone(j),nil}
 if j.Status!=Queued&&j.Status!=Running{return Job{},ErrConflict}
 j.Status=Cancelled;j.UpdatedAt=q.now()
 if err:=q.save(j);err!=nil{return Job{},err}
 q.jobs[id]=j
 if q.activeID==id&&q.activeCancel!=nil{q.activeCancel()}
 return clone(j),nil
}

func(q *Queue) Output(id string)(*os.File,error){
 q.mu.Lock();defer q.mu.Unlock()
 j,ok:=q.jobs[id];if !ok{return nil,ErrNotFound}
 if j.Status!=Succeeded{return nil,ErrConflict}
 return os.Open(filepath.Join(q.root,id,"output.mp4"))
}
