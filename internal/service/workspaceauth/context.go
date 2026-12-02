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
 if err:=Revalidate(ctx);err!=nil{return registry.Principal{},err}
 p,ok:=ctx.Value(principalKey{}).(registry.Principal)
 if !ok || p.SessionID==""{return registry.Principal{},registry.ErrForbidden}
 return p,nil
}

type validatorKey struct{}

// WithValidator attaches a transport-owned credential recheck.
func WithValidator(ctx context.Context,validate func()bool)context.Context{
 return context.WithValue(ctx,validatorKey{},validate)
}

func Revalidate(ctx context.Context)error{
 if err:=ctx.Err();err!=nil{return err}
 if validate,ok:=ctx.Value(validatorKey{}).(func()bool);ok && !validate(){return registry.ErrForbidden}
 return nil
}
