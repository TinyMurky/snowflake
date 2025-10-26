package snowflake_test

import (
	"sort"
	"sync"
	"testing"
	"time"

	snowflake "github.com/TinyMurky/snowflake"
)

func TestGeneratorIntegrationSequential(t *testing.T) {
	gen, err := snowflake.NewGenerator()
	if err != nil {
		t.Fatalf("failed to create generator: %v", err)
	}

	const total = 256
	prev := snowflake.SID(-1)
	seen := make(map[snowflake.SID]struct{}, total)

	for i := 0; i < total; i++ {
		id, err := gen.NextID(1)
		if err != nil {
			t.Fatalf("NextID failed: %v", err)
		}

		if _, ok := seen[id]; ok {
			t.Fatalf("duplicate id detected: %d", id)
		}
		seen[id] = struct{}{}

		if prev >= 0 && id <= prev {
			t.Fatalf("ids must be strictly increasing, got %d after %d", id, prev)
		}
		prev = id
	}
}

func TestGeneratorIntegrationHighConcurrency(t *testing.T) {
	epoch := time.Now().Add(-time.Minute)
	gen, err := snowflake.NewGenerator(
		snowflake.WithNodeBits(20),
		snowflake.WithStepBits(2),
		snowflake.WithEpoch(epoch),
	)
	if err != nil {
		t.Fatalf("failed to create generator: %v", err)
	}

	const (
		workers        = 32
		perWorker      = 16
		totalIDs       = workers * perWorker
		stepBits       = 2
		nodeBits       = 20
		stepMask       = (1 << stepBits) - 1
		nodeMask       = (1 << nodeBits) - 1
		timestampShift = nodeBits + stepBits
	)

	startCh := make(chan struct{})
	var wg sync.WaitGroup

	ids := make([]snowflake.SID, 0, totalIDs)
	var mu sync.Mutex

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func(node int64) {
			defer wg.Done()
			<-startCh

			for j := 0; j < perWorker; j++ {
				id, err := gen.NextID(node)
				if err != nil {
					t.Errorf("NextID failed: %v", err)
					return
				}

				mu.Lock()
				ids = append(ids, id)
				mu.Unlock()
			}
		}(int64(i) & int64(nodeMask))
	}

	close(startCh)
	wg.Wait()

	if len(ids) != totalIDs {
		t.Fatalf("unexpected number of ids: got %d, want %d", len(ids), totalIDs)
	}

	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})

	for i := 1; i < len(ids); i++ {
		if ids[i] == ids[i-1] {
			t.Fatalf("duplicate id detected: %d", ids[i])
		}
	}

	timestamps := make(map[int64]int)
	for _, id := range ids {
		ts := int64(id) >> timestampShift
		node := (int64(id) >> stepBits) & int64(nodeMask)
		step := int64(id) & int64(stepMask)

		if node >= (1 << nodeBits) {
			t.Fatalf("node id overflow detected: %d", node)
		}
		if step > int64(stepMask) {
			t.Fatalf("step overflow detected: %d", step)
		}

		timestamps[ts]++
	}

	if len(timestamps) < 2 {
		t.Fatalf("expected ids to span multiple milliseconds, got %d buckets", len(timestamps))
	}
}
