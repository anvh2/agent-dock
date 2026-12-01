package workspaceauth

import (
 "context"

 registry "github.com/anvh2/agent-dock/internal/store/workspace"
)

type principalKey struct{}

// WithPrincipal is for trusted transport middleware only.
func WithPrincipal(ctx context.Context,p registry.Principal) context.Context {
 return context.WithValue(ctx,principalKey{},p)
}

func Principal(ctx context.Context)(registry.Principal,error){
 p,ok:=ctx.Value(principalKey{}).(registry.Principal)
 if !ok || p.SessionID==""{return registry.Principal{},registry.ErrForbidden}
 return p,nil
}
