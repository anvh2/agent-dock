//go:build !darwin && !linux

package main

import "errors"

func lockWorkspaceServer(_ string)(func(),error){
 return nil,errors.New("multi-workspace server locking is supported on macOS and Linux only")
}
