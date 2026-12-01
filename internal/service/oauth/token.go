package oauth

import (
 "crypto/sha256"
 "errors"
 oauthstore "github.com/anvh2/agent-dock/internal/store/oauth"
 "time"
)

const accessTTL = 15*time.Minute
const sessionTTL = 24*time.Hour

type Tokens struct {
 AccessToken string `json:"access_token"`
 RefreshToken string `json:"refresh_token"`
 TokenType string `json:"token_type"`
 ExpiresIn int `json:"expires_in"`
}

type session struct {
 client string
 id string
 access [32]byte
 accessExpiry time.Time
 expires time.Time
}

func persistedSession(key [32]byte,v session)oauthstore.Session{
 return oauthstore.Session{RefreshHash:key,ClientID:v.client,ID:v.id,AccessHash:v.access,AccessExpiry:v.accessExpiry,Expires:v.expires}
}
func(s *Service) saveSession(key [32]byte,v session)error{
 if s.store==nil{return nil};return s.store.Save(persistedSession(key,v))
}
func(s *Service) deleteSession(key [32]byte)error{
 if s.store==nil{return nil};return s.store.Delete(key)
}

func (s *Service) issue(client string, expiry time.Time) (Tokens,error) {
 access,refresh:=randomID(),randomID()
 now:=time.Now()
 accessExpiry:=now.Add(accessTTL)
 if expiry.Before(accessExpiry) { accessExpiry=expiry }
 key:=sha256.Sum256([]byte(refresh))
 v:=session{client:client,id:randomID(),access:sha256.Sum256([]byte(access)),accessExpiry:accessExpiry,expires:expiry}
 if err:=s.saveSession(key,v);err!=nil{return Tokens{},err}
 s.sessions[key]=v
 return Tokens{AccessToken:access,RefreshToken:refresh,TokenType:"Bearer",ExpiresIn:int(time.Until(accessExpiry).Seconds())},nil
}

func (s *Service) Exchange(code,client,redirect,verifier string) (Tokens,error) {
 if err:=s.Redeem(code,client,redirect,verifier);err!=nil { return Tokens{},err }
 s.mu.Lock()
 defer s.mu.Unlock()
 now:=time.Now()
 for k,v:=range s.sessions { if !now.Before(v.expires) { if err:=s.deleteSession(k);err!=nil{return Tokens{},err};delete(s.sessions,k) } }
 if len(s.sessions)>=128 { return Tokens{},ErrInvalidGrant }
 return s.issue(client,now.Add(sessionTTL))
}

func (s *Service) Refresh(client,refresh string) (Tokens,error) {
 s.mu.Lock()
 defer s.mu.Unlock()
 key:=sha256.Sum256([]byte(refresh))
 v,ok:=s.sessions[key]
 if !ok || v.client!=client || !time.Now().Before(v.expires) { return Tokens{},ErrInvalidGrant }
 if s.store!=nil {
  access,nextRefresh:=randomID(),randomID()
  accessExpiry:=time.Now().Add(accessTTL)
  if v.expires.Before(accessExpiry){accessExpiry=v.expires}
  nextKey:=sha256.Sum256([]byte(nextRefresh))
  next:=session{client:client,id:v.id,access:sha256.Sum256([]byte(access)),accessExpiry:accessExpiry,expires:v.expires}
  if err:=s.store.Rotate(key,persistedSession(nextKey,next));err!=nil{
   if errors.Is(err,oauthstore.ErrRotationConflict){return Tokens{},ErrInvalidGrant};return Tokens{},err
  }
  delete(s.sessions,key)
  s.sessions[nextKey]=next
  return Tokens{AccessToken:access,RefreshToken:nextRefresh,TokenType:"Bearer",ExpiresIn:int(time.Until(accessExpiry).Seconds())},nil
 }
 delete(s.sessions,key)
 tokens,err:=s.issue(client,v.expires)
 if err==nil {k:=sha256.Sum256([]byte(tokens.RefreshToken));next:=s.sessions[k];next.id=v.id;s.sessions[k]=next}
 return tokens,err
}

func (s *Service) ValidAccess(access string) bool {
 _,ok:=s.AccessClient(access)
 return ok
}

// AccessClient returns identity only for a currently valid access token.
func (s *Service) AccessClient(access string) (string,bool) {
 client,_,ok:=s.AccessIdentity(access)
 return client,ok
}

func (s *Service) AccessIdentity(access string)(string,string,bool){
 if access=="" { return "","",false }
 key:=sha256.Sum256([]byte(access))
 s.mu.Lock()
 defer s.mu.Unlock()
 now:=time.Now()
 for _,v:=range s.sessions { if v.access==key && now.Before(v.accessExpiry) && now.Before(v.expires) { return v.client,v.id,true } }
 return "","",false
}

func (s *Service) Revoke(client,token string) error {
 key:=sha256.Sum256([]byte(token))
 s.mu.Lock()
 defer s.mu.Unlock()
 for k,v:=range s.sessions { if v.client==client && (k==key || v.access==key) {
  if err:=s.deleteSession(k);err!=nil{return err}
  delete(s.sessions,k)
 } }
 return nil
}
