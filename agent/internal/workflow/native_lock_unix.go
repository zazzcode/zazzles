//go:build darwin || linux

package workflow

import (
	"errors"
	"os"
	"syscall"
)

const nativeDispatchSupported = true

func lockNative(root *os.Root, finding string) (func(), error) {
	file, err := root.OpenFile(".pending-native-lock-"+hash([]byte(finding)), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errors.New("native effect still in flight for this finding")
		}
		return nil, err
	}
	return func() { _ = file.Close() }, nil
}
