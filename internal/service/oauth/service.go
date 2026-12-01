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
 oauthstore "github.com/anvh2/agent-dock/internal/store/oauth"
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
 store *oauthstore.Store
}

func New(owner string) (*Service, error) {
 if len(owner) < 32 { return nil, errors.New("owner secret too short") }
 return &Service{owner: sha256.Sum256([]byte(owner)), pending: make(map[string]grant), codes: make(map[string]grant), sessions: make(map[[32]byte]session)}, nil
}

func NewPersistent(owner string,db *sql.DB) (*Service,error) {
 s,err:=New(owner)
 if err!=nil {return nil,err}
 if err=oauthstore.Migrate(db);err!=nil{return nil,err}
 s.store=oauthstore.New(db)
 rows,err:=s.store.Sessions(time.Now())
 if err!=nil{return nil,err}
 for _,v:=range rows{s.sessions[v.RefreshHash]=session{client:v.ClientID,id:v.ID,access:v.AccessHash,accessExpiry:v.AccessExpiry,expires:v.Expires}}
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

