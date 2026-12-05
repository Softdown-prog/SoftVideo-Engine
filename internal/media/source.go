package media
import "path/filepath"
// Source resolves only a registered local asset.
func (s *Store) Source(id string)(string,error){
 a,err:=s.Get(id);if err!=nil{return "",err}
 if a.Kind!=""{return "",ErrInvalid}
 return filepath.Join(s.root,id,"source"),nil
}

// PNGSource resolves only normalized PNG assets.
func (s *Store) PNGSource(id string)(string,error){
 a,err:=s.Get(id);if err!=nil{return "",err}
 if a.Kind!=PNGKind{return "",ErrInvalid}
 return filepath.Join(s.root,id,"source"),nil
}
