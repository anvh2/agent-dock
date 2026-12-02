package models

import ("net/url";"strings")

type Capability string

const (
 Read Capability = "READ"
 GitInspect Capability = "GIT_INSPECT"
 GitPull Capability = "GIT_PULL"
 GoExecute Capability = "GO_EXECUTE"
)

type Principal struct {
 Issuer string
 ClientID string
 SessionID string
}

func (p Principal) Valid() bool {
 u,err:=url.Parse(p.Issuer)
 return err==nil && u.Scheme=="https" && u.Hostname()!="" && u.User==nil && u.Path=="" && u.RawQuery=="" && u.Fragment=="" && !u.ForceQuery && len(p.ClientID)<=256 && strings.TrimSpace(p.ClientID)!="" && len(p.SessionID)<=128
}

func (c Capability) Valid() bool {
 return c==Read || c==GitInspect || c==GitPull || c==GoExecute
}

type ExecutionStatus string
const (
 ExecutionRunning ExecutionStatus = "RUNNING"
 ExecutionSucceeded ExecutionStatus = "SUCCEEDED"
 ExecutionFailed ExecutionStatus = "FAILED"
 ExecutionTimedOut ExecutionStatus = "TIMED_OUT"
 ExecutionInterrupted ExecutionStatus = "INTERRUPTED"
)
func(s ExecutionStatus) TerminalResult()bool{return s==ExecutionSucceeded||s==ExecutionFailed||s==ExecutionTimedOut}
