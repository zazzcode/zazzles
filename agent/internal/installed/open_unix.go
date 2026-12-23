//go:build unix

package installed

import "syscall"

// nonblock keeps a file that became a named pipe after the check from blocking the open.
const nonblock = syscall.O_NONBLOCK
