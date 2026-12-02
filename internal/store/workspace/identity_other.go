//go:build !darwin && !linux

package workspace

import "errors"

func directoryIdentity(path string)(string,error){
 return "",errors.New("workspace identity unsupported on this platform")
}
