package metrics

import (
	"runtime"
)

// getGoMaxProcs returns the maximum number of CPUs that can be executing simultaneously.
func getGoMaxProcs() int {
	return runtime.GOMAXPROCS(0)
}
