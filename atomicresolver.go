package snowflake

import (
	"errors"
	"fmt"
	"math/bits"
	"sync/atomic"
)

// AtomicResolver implements StepResolver without locks by packing the current
// millisecond together with the number of issued sequence values into a single
// atomic word.
//
// The resolver keeps track of the amount of IDs that have already been emitted
// in the currently observed millisecond. When the counter reaches the capacity
// (maxStep + 1), the caller must wait until the clock advances.
type AtomicResolver struct {
	capacity  int64  // number of IDs allowed per millisecond (maxStep + 1)
	countBits uint8  // bit-width reserved for the per-millisecond counter
	countMask uint64 // mask to extract the counter from the atomic state
	state     atomic.Uint64
}

// ClockBackwardError is returned when a caller observes a millisecond earlier
// than the last one the resolver has already seen. The caller should wait
// until the clock catches up to LastMs (inclusive) before retrying.
type ClockBackwardError struct {
	LastMs int64
}

// Error implements the error interface.
func (e *ClockBackwardError) Error() string {
	return fmt.Sprintf("clock moved backwards: lastMs=%d", e.LastMs)
}

// ErrNegativeMillisecond is returned if GetNextStep is asked to operate on a
// negative millisecond offset.
var ErrNegativeMillisecond = errors.New("millisecond must be >= 0")

var _ StepResolver = (*AtomicResolver)(nil)

// NewAtomicResolver builds an AtomicResolver that can serve up to maxStep+1
// unique sequence numbers per millisecond.
//
// maxStep must be >= 0. A maxStep of 0 means only a single ID can be emitted
// within the same millisecond.
func NewAtomicResolver(maxStep int64) (*AtomicResolver, error) {
	if maxStep < 0 {
		return nil, fmt.Errorf("maxStep must be >= 0, got %d", maxStep)
	}

	capacity := maxStep + 1

	// We need enough bits to represent the counter, inclusive of the sentinel
	// value when the bucket is full. bits.Len(0) == 0, so guard the corner case.
	countBits := uint8(bits.Len(uint(capacity)))
	if countBits == 0 {
		countBits = 1
	}

	countMask := uint64(1<<countBits) - 1

	r := &AtomicResolver{
		capacity:  capacity,
		countBits: countBits,
		countMask: countMask,
	}

	// Initializes the state to millisecond -1 so that the first call (no matter
	// which millisecond) is always considered to be newer.
	r.state.Store(packResolverState(-1, 0, countBits, countMask))

	return r, nil
}

// GetNextStep implements StepResolver.
// Counter start at sequence 0
//
// It returns:
//  1. The sequence number for the requested millisecond.
//  2. A boolean signalling whether the caller should retry in a newer
//     millisecond (true if the capacity has been exhausted or the clock
//     moved backwards).
//  3. An error (non-nil only for invalid input or when the clock regressed).
func (r *AtomicResolver) GetNextStep(ms int64) (int64, bool, error) {
	if ms < 0 {
		return 0, false, ErrNegativeMillisecond
	}

	for {
		current := r.state.Load()
		lastMs, counter := unpackResolverState(current, r.countBits, r.countMask)

		switch {
		case ms < lastMs:
			return 0, true, &ClockBackwardError{LastMs: lastMs}

		case ms > lastMs:
			// Next sequence will be 1
			nextState := packResolverState(ms, 1, r.countBits, r.countMask)
			if r.state.CompareAndSwap(current, nextState) {
				// First caller for a newer millisecond obtains sequence 0.
				return 0, false, nil
			}

		default:
			if counter >= uint64(r.capacity) {
				return 0, true, nil
			}

			nextCounter := counter + 1
			nextState := packResolverState(ms, nextCounter, r.countBits, r.countMask)

			if r.state.CompareAndSwap(current, nextState) {
				// counter reflects the number of IDs already issued, therefore the
				// next sequence is simply that count.
				return int64(counter), false, nil
			}
		}
	}
}

func packResolverState(ms int64, counter uint64, countBits uint8, countMask uint64) uint64 {
	storedMs := uint64(ms + 1) // shift to make room for sentinel -1
	return (storedMs << countBits) | (counter & countMask)
}

func unpackResolverState(state uint64, countBits uint8, countMask uint64) (int64, uint64) {
	ms := int64(state>>countBits) - 1
	counter := state & countMask
	return ms, counter
}
