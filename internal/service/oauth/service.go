package oauth

import (
 "crypto/rand"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/base64"
 "errors"
 "net/url"
 "sync"
 "database/sql"
 "time"
)

var ErrInvalidGrant = errors.New("invalid grant")

type Request struct {
 ClientID string
 RedirectURI string
 Challenge string
 State string
}

type grant struct {
 request Request
 expires time.Time
 approvalID string
}

type Service struct {
 mu sync.Mutex
 owner [32]byte
 pending map[string]grant
 codes map[string]grant
 sessions map[[32]byte]session
 db *sql.DB
}

func New(owner string) (*Service, error) {
 if len(owner) < 32 { return nil, errors.New("owner secret too short") }
 return &Service{owner: sha256.Sum256([]byte(owner)), pending: make(map[string]grant), codes: make(map[string]grant), sessions: make(map[[32]byte]session)}, nil
}

func NewPersistent(owner string,db *sql.DB) (*Service,error) {
 s,err:=New(owner)
 if err!=nil {return nil,err}
 s.db=db
 if err=ensureSessionIDs(db);err!=nil{return nil,err}
 if _,err=db.Exec("DELETE FROM oauth_sessions WHERE session_expires_at <= ?",time.Now().UnixNano());err!=nil{return nil,err}
 rows,err:=db.Query("SELECT refresh_hash,client_id,access_hash,access_expires_at,session_expires_at,session_id FROM oauth_sessions WHERE session_expires_at > ?",time.Now().UnixNano())
 if err!=nil {return nil,err}
 defer rows.Close()
 for rows.Next() {
  var refresh,access []byte
  var client,id string
  var accessExpiry,expiry int64
  if err=rows.Scan(&refresh,&client,&access,&accessExpiry,&expiry,&id);err!=nil{return nil,err}
  if len(refresh)!=32 || len(access)!=32 {return nil,errors.New("invalid persisted OAuth session hash")}
  var key,accessKey [32]byte
  copy(key[:],refresh)
  copy(accessKey[:],access)
  s.sessions[key]=session{client:client,id:id,access:accessKey,accessExpiry:time.Unix(0,accessExpiry),expires:time.Unix(0,expiry)}
 }
 if err=rows.Err();err!=nil{return nil,err}
 return s,nil
}

func randomID() string {
 return base64.RawURLEncoding.EncodeToString(randBytes())
}

func randBytes() []byte {
 b := make([]byte, 32)
 if _, err := rand.Read(b); err != nil { panic(err) }
 return b
}

func validPKCE(s string) bool {
 if len(s) < 43 || len(s) > 128 { return false }
 for _, c := range s {
  if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~') { return false }
 }
 return true
}

// Begin accepts only a redirect URI already verified against the client registry by the caller.
func (s *Service) Begin(req Request, registeredRedirect string) (string, error) {
 u, err := url.Parse(req.RedirectURI)
 decoded, decodeErr := base64.RawURLEncoding.DecodeString(req.Challenge)
 if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" || req.ClientID == "" || req.RedirectURI != registeredRedirect || decodeErr != nil || len(decoded) != 32 || base64.RawURLEncoding.EncodeToString(decoded) != req.Challenge {
  return "", ErrInvalidGrant
 }
 s.mu.Lock()
 defer s.mu.Unlock()
 now := time.Now()
 for k, v := range s.pending { if !now.Before(v.expires) { delete(s.pending,k) } }
 if len(s.pending) >= 128 { return "", errors.New("too many pending requests") }
 id := randomID()
 s.pending[id] = grant{request:req, expires:now.Add(5*time.Minute)}
 return id,nil
}

// Approve requires the owner's secret and consumes the pending request.
func (s *Service) Approve(id, owner string) (string, Request, error) {
 actual := sha256.Sum256([]byte(owner))
 if subtle.ConstantTimeCompare(s.owner[:], actual[:]) != 1 { return "", Request{}, ErrInvalidGrant }
 s.mu.Lock()
 defer s.mu.Unlock()
 now := time.Now()
 g, ok := s.pending[id]
 if !ok || !now.Before(g.expires) {
  for code,approved:=range s.codes { if approved.approvalID==id && now.Before(approved.expires) { return code,approved.request,nil } }
  return "", Request{}, ErrInvalidGrant
 }
 for k,v := range s.codes { if !now.Before(v.expires) { delete(s.codes,k) } }
 if len(s.codes) >= 128 { return "", Request{}, errors.New("too many outstanding codes") }
 delete(s.pending,id)
 code := randomID()
 g.expires = now.Add(time.Minute)
 g.approvalID = id
 s.codes[code] = g
 return code,g.request,nil
}

// Redeem consumes a code only after checking client, redirect and S256 verifier.
// Token issuance is deliberately left to the transport integration.
func (s *Service) Redeem(code, clientID, redirectURI, verifier string) error {
 if !validPKCE(verifier) { return ErrInvalidGrant }
 digest := sha256.Sum256([]byte(verifier))
 challenge := base64.RawURLEncoding.EncodeToString(digest[:])
 s.mu.Lock()
 defer s.mu.Unlock()
 g,ok := s.codes[code]
 if !ok || !time.Now().Before(g.expires) || g.request.ClientID != clientID || g.request.RedirectURI != redirectURI || subtle.ConstantTimeCompare([]byte(challenge), []byte(g.request.Challenge)) != 1 { return ErrInvalidGrant }
 delete(s.codes,code)
 return nil
}

 // Deny consumes a pending request without issuing a code.
func (s *Service) Deny(id string) (Request,error) {
 s.mu.Lock()
 defer s.mu.Unlock()
 g,ok:=s.pending[id]
 if !ok || !time.Now().Before(g.expires) { return Request{},ErrInvalidGrant }
 delete(s.pending,id)
 return g.request,nil
}

func ensureSessionIDs(db *sql.DB) error {
 rows,err:=db.Query("PRAGMA table_info(oauth_sessions)");if err!=nil{return err}
 found:=false
 for rows.Next(){var cid,notnull,pk int;var name,typ string;var defaultValue any;if err=rows.Scan(&cid,&name,&typ,&notnull,&defaultValue,&pk);err!=nil{rows.Close();return err};if name=="session_id"{found=true}}
 err=rows.Err();rows.Close();if err!=nil{return err}
 if !found {if _,err=db.Exec("ALTER TABLE oauth_sessions ADD COLUMN session_id TEXT NOT NULL DEFAULT ''");err!=nil{return err}}
 _,err=db.Exec("UPDATE oauth_sessions SET session_id=lower(hex(randomblob(32))) WHERE session_id=''");return err
}
