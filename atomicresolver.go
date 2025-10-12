package snowflake

import "sync/atomic"

// AtomicResolver implement lock free StepResolver
// by using atomic package
type AtomicResolver struct {
	// MaxStep is maximum step can be in a millisecond
	MaxStep int64

	// LastStep should be >= 0 and <= maxStep
	LastStep atomic.Int64

	// Last millisecond
	LastMs atomic.Int64
}

var _ StepResolver = (*AtomicResolver)(nil)

// NewAtomicResolver will return new resolver with maxStep
func NewAtomicResolver(maxStep int64) *AtomicResolver {
	return &AtomicResolver{
		MaxStep: maxStep,
	}
}

// GetNextStep returns the following values:
//
//  1. int64 nextStep: the next step within the given millisecond (starts at 0)
//  2. bool waitNextRound: true if the caller should wait for the next millisecond
//     (either because the step limit for the current millisecond is reached,
//     or because the provided ms is behind the last observed millisecond)
//  3. error
//
// Behavior:
//   - If lastMs > ms, the clock went backwards: ask the caller to wait.
//   - If lastMs == ms, we try to advance the step. When wrapping to 0, it
//     means the per-millisecond capacity is exhausted, so we ask to wait.
//   - Otherwise (newer millisecond), we set step to 0 for the first call.
//
// The updates to LastMs and LastStep are done via CAS to ensure lock-free
// correctness under contention.
func (r *AtomicResolver) GetNextStep(ms int64) (int64, bool, error) {
	var lastStep int64
	var lastMs int64
	var nextStep int64

	for {
		lastStep = r.LastStep.Load()
		lastMs = r.LastMs.Load()
		nextStep = 0 // default for the first call in a new millisecond

		// Clock moved backwards; refuse and let the caller retry in a newer ms.
		if lastMs > ms {
			return 0, true, nil
		}

		// Same millisecond: advance the step. If it wraps to 0, capacity is full.
		if lastMs == ms {
			nextStep = (lastStep + 1) % r.MaxStep
			if nextStep == 0 {
				return 0, true, nil
			}
		}

		// Commit both ms and step atomically via CAS; retry on contention.
		if r.LastMs.CompareAndSwap(lastMs, ms) && r.LastStep.CompareAndSwap(lastStep, nextStep) {
			return nextStep, false, nil
		}
	}
}
