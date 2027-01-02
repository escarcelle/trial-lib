// Package testhook lets filesafe/filesafetest set the cause of the error
// types whose fields are unexported, and what the kernel says is mounted.
// Being internal, code outside the module cannot import it.
package testhook

import "sync/atomic"

// Mounts is read in place of /proc/self/mountinfo while a test has set it.
var Mounts atomic.Pointer[string]

// SetWriteCause sets the cause of we, a *filesafe.WriteError. filesafe's init
// sets it; we is an any because this package cannot import filesafe.
var SetWriteCause func(we any, cause error)
