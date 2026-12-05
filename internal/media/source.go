package media
import "path/filepath"
// Source resolves only a registered local asset.
func (s *Store) Source(id string)(string,error){
 if _,err:=s.Get(id);err!=nil{return "",err}
 return filepath.Join(s.root,id,"source"),nil
}
