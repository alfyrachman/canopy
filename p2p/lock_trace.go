package p2p

import (
	"runtime"
	"runtime/debug"
	"sync"
	"time"

	"github.com/canopy-network/canopy/lib"
)

// lockWithTrace acquires a mutex and logs if the wait exceeds 100ms.
// The returned func must be called to unlock.
func lockWithTrace(name string, mux *sync.RWMutex, logger lib.LoggerI) func() {
	start := time.Now()
	mux.Lock()
	traceLockWait(name, "lock", start, logger)
	return func() { mux.Unlock() }
}

// rlockWithTrace acquires a read lock and logs if the wait exceeds 100ms.
// The returned func must be called to unlock.
func rlockWithTrace(name string, mux *sync.RWMutex, logger lib.LoggerI) func() {
	start := time.Now()
	mux.RLock()
	traceLockWait(name, "rlock", start, logger)
	return func() { mux.RUnlock() }
}

// traceLockWait logs the caller of a lock acquisition that waited longer than 100ms
func traceLockWait(name, kind string, start time.Time, logger lib.LoggerI) {
	wait := time.Since(start)
	if wait <= 100*time.Millisecond {
		return
	}
	// skip this frame and the *WithTrace frame to report the actual caller
	if pc, file, line, ok := runtime.Caller(2); ok {
		logger.Warnf("%s mux %s wait: %s caller=%s:%d (%s)\n%s", name, kind, wait, file, line, runtime.FuncForPC(pc).Name(), debug.Stack())
	} else {
		logger.Warnf("%s mux %s wait: %s\n%s", name, kind, wait, debug.Stack())
	}
}
