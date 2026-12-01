package oauth

import (
 "crypto/sha256"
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
 access [32]byte
 accessExpiry time.Time
 expires time.Time
}

func (s *Service) issue(client string, expiry time.Time) Tokens {
 access,refresh:=randomID(),randomID()
 now:=time.Now()
 accessExpiry:=now.Add(accessTTL)
 if expiry.Before(accessExpiry) { accessExpiry=expiry }
 s.sessions[sha256.Sum256([]byte(refresh))]=session{client:client,access:sha256.Sum256([]byte(access)),accessExpiry:accessExpiry,expires:expiry}
 return Tokens{AccessToken:access,RefreshToken:refresh,TokenType:"Bearer",ExpiresIn:int(time.Until(accessExpiry).Seconds())}
}

func (s *Service) Exchange(code,client,redirect,verifier string) (Tokens,error) {
 if err:=s.Redeem(code,client,redirect,verifier);err!=nil { return Tokens{},err }
 s.mu.Lock()
 defer s.mu.Unlock()
 now:=time.Now()
 for k,v:=range s.sessions { if !now.Before(v.expires) { delete(s.sessions,k) } }
 if len(s.sessions)>=128 { return Tokens{},ErrInvalidGrant }
 return s.issue(client,now.Add(sessionTTL)),nil
}

func (s *Service) Refresh(client,refresh string) (Tokens,error) {
 s.mu.Lock()
 defer s.mu.Unlock()
 key:=sha256.Sum256([]byte(refresh))
 v,ok:=s.sessions[key]
 if !ok || v.client!=client || !time.Now().Before(v.expires) { return Tokens{},ErrInvalidGrant }
 delete(s.sessions,key)
 return s.issue(client,v.expires),nil
}

func (s *Service) ValidAccess(access string) bool {
 if access=="" { return false }
 key:=sha256.Sum256([]byte(access))
 s.mu.Lock()
 defer s.mu.Unlock()
 now:=time.Now()
 for _,v:=range s.sessions { if v.access==key && now.Before(v.accessExpiry) && now.Before(v.expires) { return true } }
 return false
}

func (s *Service) Revoke(client,token string) {
 key:=sha256.Sum256([]byte(token))
 s.mu.Lock()
 defer s.mu.Unlock()
 for k,v:=range s.sessions { if v.client==client && (k==key || v.access==key) { delete(s.sessions,k) } }
}
