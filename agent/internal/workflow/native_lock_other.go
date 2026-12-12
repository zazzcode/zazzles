//go:build !darwin && !linux

package workflow

import "os"

const nativeDispatchSupported = false

func lockNative(*os.Root, string) (func(), error) { return func() {}, nil }
