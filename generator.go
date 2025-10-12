package snowflake

import (
	"fmt"
	"time"
)

// SIDConstructor will format timestamp, nodeID, stepCnt into snowflakeID
type SIDConstructor interface {
	GenID(ms, nodeID, stepCnt int64) (SID, error)
	GetMaxStep() int64
}

// StepResolver need to return next step when being called
type StepResolver interface {
	// GetNextStep return values as defined below
	// 	1. int64 nextStepCnt, what is the next step of current millisecont
	// 	2. bool waitNextRound, if step already pass over the maximun step, wait until next round to get new Step
	// 	3. error
	GetNextStep(ms int64) (int64, bool, error)
}

// Generator will generate nextID
type Generator struct {
	Constructor SIDConstructor
	Resolver    StepResolver
	Epoch       time.Time
}

// NewGenerator create new generator
func NewGenerator(opts ...Opt) (*Generator, error) {
	options := &Options{
		nodeBits: 10,
		stepBits: 12,
		// Twitter epoch started at 2010/11/4
		epoch: time.Date(2010, time.November, 4, 0, 0, 0, 0, time.UTC),
	}

	for _, opt := range opts {
		opt.Apply(options)
	}

	constructor, err := NewIDConstructor(options.nodeBits, options.stepBits)

	if err != nil {
		return nil, err
	}
	resolver := NewAtomicResolver(constructor.GetMaxStep())

	newGenerator := &Generator{
		Constructor: constructor,
		Resolver:    resolver,
		Epoch:       options.epoch,
	}

	return newGenerator, nil
}

// NextID use NextID to generate snowflake id and return an error.
// This function is thread safe.
func (g *Generator) NextID(nodeID int64) (SID, error) {
	for {
		timeSinceEpoch := time.Since(g.Epoch)

		if timeSinceEpoch < 0 {
			return 0, fmt.Errorf("epoch %v is after time.Now (%v)", g.Epoch, time.Now())
		}

		ms := timeSinceEpoch.Milliseconds()

		step, waitNextRound, err := g.Resolver.GetNextStep(ms)

		if err != nil {
			return 0, err
		}

		if waitNextRound {
			continue
		}

		sid, err := g.Constructor.GenID(ms, nodeID, step)

		if err != nil {
			return 0, err
		}

		return sid, nil
	}
}
