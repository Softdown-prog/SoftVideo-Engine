package auth

import (
 "crypto/subtle"
 "encoding/hex"
 "errors"
 "strings"
)

// Tokens are 32 random bytes represented by 64 lowercase hexadecimal digits.
func ValidToken(s string)bool{
 if len(s)!=64||s!=strings.ToLower(s){return false}
 _,err:=hex.DecodeString(s)
 return err==nil
}

type Policy struct{write,read string}
func NewPolicy(write,read string)(Policy,error){
 if write==""&&read==""{return Policy{},nil}
 if !ValidToken(write)||read!=""&&(!ValidToken(read)||equal(write,read)){return Policy{},errors.New("invalid API token configuration")}
 return Policy{write:write,read:read},nil
}
func equal(a,b string)bool{return subtle.ConstantTimeCompare([]byte(a),[]byte(b))==1}
func(p Policy)Enabled()bool{return p.write!=""}
func(p Policy)Role(token string)string{
 if !p.Enabled()||!ValidToken(token){return ""}
 if equal(token,p.write){return "write"}
 if p.read!=""&&equal(token,p.read){return "read"}
 return ""
}
