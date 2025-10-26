package snowflake

import (
	"errors"
	"fmt"
	"time"
)

// SIDConstructor formats timestamp, node ID and step counter into a Snowflake ID.
type SIDConstructor interface {
	GenID(ms, nodeID, stepCnt int64) (SID, error)
	GetMaxStep() int64
}

// StepResolver returns the next step counter for a given millisecond.
type StepResolver interface {
	// GetNextStep returns:
	//   1. The sequence/step counter associated with ms.
	//   2. Whether the caller should wait for the next millisecond.
	//   3. An error (non-nil on invalid input or when the clock regresses).
	GetNextStep(ms int64) (int64, bool, error)
}

// Generator produces Snowflake IDs with millisecond resolution.
//
// The generator is safe for concurrent use.
type Generator struct {
	Constructor SIDConstructor
	Resolver    StepResolver
	Epoch       time.Time
}

// NewGenerator creates a generator using configurable options. By default it
// allocates 10 bits for the node identifier, 12 bits for the per-millisecond
// sequence counter and uses the original Twitter epoch (2010-11-04 UTC).
func NewGenerator(opts ...Opt) (*Generator, error) {
	options := &Options{
		nodeBits: 10,
		stepBits: 12,
		epoch:    time.Date(2010, time.November, 4, 0, 0, 0, 0, time.UTC),
	}

	for _, opt := range opts {
		opt.Apply(options)
	}

	constructor, err := NewIDConstructor(options.nodeBits, options.stepBits)
	if err != nil {
		return nil, err
	}

	resolver, err := NewAtomicResolver(constructor.GetMaxStep())
	if err != nil {
		return nil, err
	}

	return &Generator{
		Constructor: constructor,
		Resolver:    resolver,
		Epoch:       options.epoch,
	}, nil
}

// NextID returns the next Snowflake identifier for the supplied node ID.
//
// The method blocks when the millisecond bucket is exhausted and automatically
// waits for the next tick. If the system clock moves backwards it waits until
// the wall clock catches up.
func (g *Generator) NextID(nodeID int64) (SID, error) {
	for {
		now := time.Now()

		timeSinceEpoch := now.Sub(g.Epoch)
		if timeSinceEpoch < 0 {
			return 0, fmt.Errorf("epoch %v is after time.Now (%v)", g.Epoch, now)
		}

		ms := timeSinceEpoch.Milliseconds()

		step, waitNextRound, err := g.Resolver.GetNextStep(ms)
		if err != nil {
			var clockErr *ClockBackwardError
			if errors.As(err, &clockErr) {
				g.waitUntilMillisecond(clockErr.LastMs + 1)
				continue
			}
			return 0, err
		}

		if waitNextRound {
			g.waitUntilMillisecond(ms + 1)
			continue
		}

		sid, err := g.Constructor.GenID(ms, nodeID, step)
		if err != nil {
			return 0, err
		}

		return sid, nil
	}
}

func (g *Generator) waitUntilMillisecond(targetMs int64) {
	if targetMs < 0 {
		return
	}

	targetTime := g.Epoch.Add(time.Duration(targetMs) * time.Millisecond)
	sleepFor := time.Until(targetTime)
	if sleepFor > 0 {
		time.Sleep(sleepFor)
	}
}
