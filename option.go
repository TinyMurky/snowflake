package snowflake

import "time"

// Options holds internal configuration used when creating a generator.
//
//   - nodeBits: number of bits allocated to the node ID.
//     Max nodes = 2^nodeBits.
//   - stepBits: number of bits allocated to the per-tick sequence counter.
//     Max sequence per tick = 2^stepBits - 1.
//   - epoch:    custom epoch (time origin) used to shrink the timestamp range.
//
// Note: fields are unexported on purpose. Use Opt implementations (With*)
// to configure these values from outside the package.
type Options struct {
	nodeBits uint8
	stepBits uint8
	epoch    time.Time
}

// Opt is a functional option that mutates Options at construction time.
//
// Typical usage:
//
//	NewGenerator(WithNodeBits(10), WithStepBits(12), WithEpoch(t))
type Opt interface {
	Apply(*Options)
}

// OptNodeBits is the functional option type for configuring nodeBits.
type OptNodeBits uint8

// Ensure OptNodeBits implements Opt at compile time.
var _ Opt = OptNodeBits(0)

// Apply sets the nodeBits on the provided Options.
//
// Example: WithNodeBits(10) allows up to 1024 distinct nodes.
func (o OptNodeBits) Apply(opt *Options) {
	opt.nodeBits = uint8(o)
}

// WithNodeBits returns an option that sets the number of bits reserved for the node ID.
//
// nodeBits should be chosen so that nodeBits + stepBits (+ timestamp bits in your layout)
// fits within your target word size (commonly 63 bits for signed 64-bit integers).
func WithNodeBits(nodeBits uint8) OptNodeBits {
	return OptNodeBits(nodeBits)
}

// OptStepBits is the functional option type for configuring stepBits.
type OptStepBits uint8

// Ensure OptStepBits implements Opt at compile time.
var _ Opt = OptStepBits(0)

// Apply sets the stepBits on the provided Options.
//
// Example: WithStepBits(12) allows up to 4096 IDs per tick (e.g., per millisecond).
func (o OptStepBits) Apply(opt *Options) {
	opt.stepBits = uint8(o)
}

// WithStepBits returns an option that sets the number of bits for the per-tick sequence.
//
// Pick a value large enough for your expected peak allocation rate per tick.
func WithStepBits(stepBits uint8) OptStepBits {
	return OptStepBits(stepBits)
}

// OptEpoch is the functional option type for configuring the custom epoch.
type OptEpoch time.Time

// Ensure OptEpoch implements Opt at compile time.
var _ Opt = OptEpoch(time.Time{})

// Apply sets the epoch on the provided Options.
//
// The epoch should be a fixed point in time in the past. All generated timestamps
// are measured as a delta from this epoch to reduce required timestamp bits.
func (o OptEpoch) Apply(opt *Options) {
	opt.epoch = time.Time(o)
}

// WithEpoch returns an option that sets the custom epoch (time origin).
//
// Use a constant value (e.g., UTC midnight of a chosen date) so IDs remain comparable
// across processes and restarts.
func WithEpoch(t time.Time) OptEpoch {
	return OptEpoch(t)
}
