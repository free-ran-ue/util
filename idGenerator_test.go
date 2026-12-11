package util_test

import (
	"sync"
	"testing"

	"github.com/free-ran-ue/util"
)

func TestIdGeneratorAllocateInRange(t *testing.T) {
	const min, max uint8 = 0x01, 0x7f
	g := util.NewIdGenerator(min, max)

	seen := make(map[uint8]bool)
	for range int(max-min) + 1 {
		id, err := g.Allocate()
		if err != nil {
			t.Fatalf("unexpected error allocating id: %v", err)
		}
		if id < min || id > max {
			t.Fatalf("id %d out of range [%d, %d]", id, min, max)
		}
		if seen[id] {
			t.Fatalf("id %d allocated twice", id)
		}
		seen[id] = true
	}

	if _, err := g.Allocate(); err == nil {
		t.Fatalf("expected pool exhausted error")
	}
}

func TestIdGeneratorFirstId(t *testing.T) {
	g := util.NewIdGenerator[int64](1, 65535)

	id, err := g.Allocate()
	if err != nil {
		t.Fatalf("unexpected error allocating id: %v", err)
	}
	if id != 1 {
		t.Fatalf("unexpected first id: got %d, want 1", id)
	}
}

func TestIdGeneratorDoesNotReuseReleasedIdImmediately(t *testing.T) {
	g := util.NewIdGenerator[uint32](1, 65535)

	first, err := g.Allocate()
	if err != nil {
		t.Fatalf("unexpected error allocating id: %v", err)
	}
	if err := g.Release(first); err != nil {
		t.Fatalf("unexpected error releasing id: %v", err)
	}

	second, err := g.Allocate()
	if err != nil {
		t.Fatalf("unexpected error allocating id: %v", err)
	}
	if second == first {
		t.Fatalf("released id %d reused immediately", first)
	}
}

func TestIdGeneratorWrapAround(t *testing.T) {
	g := util.NewIdGenerator[uint8](1, 3)

	for _, want := range []uint8{1, 2, 3} {
		id, err := g.Allocate()
		if err != nil {
			t.Fatalf("unexpected error allocating id: %v", err)
		}
		if id != want {
			t.Fatalf("unexpected id: got %d, want %d", id, want)
		}
	}

	if err := g.Release(2); err != nil {
		t.Fatalf("unexpected error releasing id: %v", err)
	}

	id, err := g.Allocate()
	if err != nil {
		t.Fatalf("unexpected error allocating id: %v", err)
	}
	if id != 2 {
		t.Fatalf("unexpected id after wrap around: got %d, want 2", id)
	}
}

func TestIdGeneratorFullTypeRange(t *testing.T) {
	g := util.NewIdGenerator[uint8](0, 255)

	for range 256 {
		if _, err := g.Allocate(); err != nil {
			t.Fatalf("unexpected error allocating id: %v", err)
		}
	}

	if _, err := g.Allocate(); err == nil {
		t.Fatalf("expected pool exhausted error")
	}
}

func TestIdGeneratorInvalidRange(t *testing.T) {
	g := util.NewIdGenerator[int64](10, 1)

	if _, err := g.Allocate(); err == nil {
		t.Fatalf("expected invalid range error")
	}
}

func TestIdGeneratorReleaseNotAllocated(t *testing.T) {
	g := util.NewIdGenerator[int64](1, 10)

	if err := g.Release(1); err == nil {
		t.Fatalf("expected error releasing id that is not allocated")
	}
}

func TestIdGeneratorConcurrentAllocate(t *testing.T) {
	const workers, perWorker = 8, 100
	g := util.NewIdGenerator[int64](1, 65535)

	var (
		wg  sync.WaitGroup
		mtx sync.Mutex
	)
	seen := make(map[int64]bool)
	for range workers {
		wg.Go(func() {
			for range perWorker {
				id, err := g.Allocate()
				if err != nil {
					t.Errorf("unexpected error allocating id: %v", err)
					return
				}

				mtx.Lock()
				if seen[id] {
					t.Errorf("id %d allocated twice", id)
				}
				seen[id] = true
				mtx.Unlock()
			}
		})
	}
	wg.Wait()

	if len(seen) != workers*perWorker {
		t.Fatalf("unexpected number of ids: got %d, want %d", len(seen), workers*perWorker)
	}
}
