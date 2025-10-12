package snowflake

import (
	"fmt"
	"testing"
	"testing/synctest"
)

type result struct {
	step          int64
	waitNextRound bool
	err           error
}

// startWorker will open n different worker to getNextStep from resolver.
//
// gorourine will stop automatically
func startWorker(
	t testing.TB,
	n int,
	resolver *AtomicResolver,
	msCh <-chan int64,
	resultCh chan<- result,
) {
	t.Helper()

	for range n {
		go func() {
			// use range so that for loop will close automatically
			// when msCh is closed
			for ms := range msCh {
				step, waitNextStep, err := resolver.GetNextStep(ms)
				resultCh <- result{
					step:          step,
					waitNextRound: waitNextStep,
					err:           err,
				}
			}
		}()
	}
}

// readResultCh will read n result from resultCh and append into one slice
func readResultCh(t testing.TB, n int, resultCh <-chan result) []result {
	t.Helper()

	out := make([]result, 0, n)

	for range n {
		out = append(out, <-resultCh)
	}
	return out
}

// assertStepCover0ToMaxStep assert that all step from 0 to maxStep - 1
// are all covered by resolver
func assertStepCover0ToMaxStep(t testing.TB, results []result, maxStep int64) {
	t.Helper()

	seen := make(map[int64]bool)

	for _, res := range results {
		if res.err != nil {
			t.Fatalf("unexpected err: %v", res.err)
		}

		if res.waitNextRound {
			t.Fatal("should not wait next step")
		}

		if res.step < 0 || res.step >= maxStep {
			t.Fatalf("step out of range: %d (expect 0..%d)", res.step, maxStep-1)
		}

		seen[res.step] = true
	}

	if len(seen) != int(maxStep) {
		t.Fatalf("unique success steps=%d, want %d", len(seen), maxStep)
	}
}

func TestAtomicResolver_ConcurrentSameMs(t *testing.T) {
	const (
		n             = 32
		maxStep int64 = 8
		ms      int64 = 999
	)

	synctest.Test(t, func(*testing.T) {
		msCh := make(chan int64)
		resultCh := make(chan result, n)

		resolver := NewAtomicResolver(maxStep)

		startWorker(t, n, resolver, msCh, resultCh)

		synctest.Wait()

		for range n {
			msCh <- ms
		}
		close(msCh)

		synctest.Wait()

		close(resultCh)
		results := readResultCh(t, n, resultCh)

		synctest.Wait()

		assertStepCover0ToMaxStep(t, results[:maxStep], maxStep)

		for _, res := range results[maxStep:] {
			if !res.waitNextRound {
				t.Error("expect waitNextRound be true, got false")
			}
		}
	})
}

func TestAtomicResolver_ConcurrentToNextMs(t *testing.T) {
	synctest.Test(t, func(*testing.T) {
		const (
			maxStep int64 = 2
		)

		msCh := make(chan int64)
		resultCh := make(chan result, 4)

		resolver := NewAtomicResolver(maxStep)

		startWorker(t, 2, resolver, msCh, resultCh)

		synctest.Wait()

		for range 2 {
			msCh <- 2
		}

		synctest.Wait()

		for range 2 {
			msCh <- 3
		}

		close(msCh)
		synctest.Wait()

		results := readResultCh(t, 4, resultCh)
		close(resultCh)

		synctest.Wait()

		assertStepCover0ToMaxStep(t, results[:2], maxStep)
		assertStepCover0ToMaxStep(t, results[2:], maxStep)
	})
}

func TestAtomicResolverGetNextStep(t *testing.T) {
	t.Run("should get next step if resolver is in same millisecond", func(t *testing.T) {
		var maxStep int64 = 3
		resolver := AtomicResolver{
			MaxStep: maxStep,
		}

		type testCase struct {
			ms            int64
			step          int64
			waitNextRound bool
		}

		testCases := []testCase{
			{
				ms:            0,
				step:          1,
				waitNextRound: false,
			},
			{
				ms:            0,
				step:          2,
				waitNextRound: false,
			},
			{
				ms:            0,
				step:          0,
				waitNextRound: true,
			},
			{
				ms:            1,
				step:          0,
				waitNextRound: false,
			},
		}

		for _, tc := range testCases {

			t.Run(fmt.Sprintf("ms:%d, step:%d, waitNextRound:%t", tc.ms, tc.step, tc.waitNextRound), func(t *testing.T) {

				nextStep, waitNextRound, err := resolver.GetNextStep(tc.ms)

				AssertNoError(t, err)
				AssertEqual(t, waitNextRound, tc.waitNextRound)
				AssertEqual(t, nextStep, tc.step)

			})
		}
	})
}
