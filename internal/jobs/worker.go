package jobs

import (
 "context"
 "log"
 "os"
 "path/filepath"
)

func(q *Queue) worker(){
 defer close(q.done)
 for{
  select{case <-q.ctx.Done():return;case <-q.wake:}
  for q.runOne(){}
 }
}

func(q *Queue) runOne()bool{
 q.mu.Lock()
 if q.closed{q.mu.Unlock();return false}
 var next Job
 for _,j:=range q.jobs{
  if j.Status==Queued&&(next.ID==""||j.CreatedAt.Before(next.CreatedAt)||(j.CreatedAt.Equal(next.CreatedAt)&&j.ID<next.ID)){next=j}
 }
 if next.ID==""{q.mu.Unlock();return false}
 next.Status=Running;next.UpdatedAt=q.now()
 if err:=q.save(next);err!=nil{q.failClosed(err);q.mu.Unlock();return false}
 q.jobs[next.ID]=next
 ctx,cancel:=context.WithCancel(q.ctx)
 q.activeID=next.ID;q.activeCancel=cancel
 q.mu.Unlock()

 output:=filepath.Join(q.root,next.ID,"output.mp4")
 err:=q.renderer.Render(ctx,clone(next).Project,output)
 cancel()
 q.mu.Lock();defer q.mu.Unlock()
 q.activeID="";q.activeCancel=nil
 j:=q.jobs[next.ID]
 if j.Status==Cancelled{_ = os.Remove(output);return true}
 j.Status=Succeeded
 if err!=nil{j.Status=Failed;j.Error="render failed or interrupted"}else if info,statErr:=os.Stat(output);statErr!=nil||!info.Mode().IsRegular()||info.Size()==0{j.Status=Failed;j.Error="missing render output"}
 j.UpdatedAt=q.now()
 if j.Status!=Succeeded{_ = os.Remove(output)}
 if err=q.save(j);err!=nil{q.failClosed(err);return false}
 q.jobs[j.ID]=j
 return true
}

// Called with the mutex held. Stop accepting work when state cannot be persisted.
func(q *Queue) failClosed(err error){log.Printf("render queue persistence failed: %v",err);q.closed=true;q.stop()}
