package util

import (
	"fmt"
	"sync"
)

type integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// IdGenerator allocates unique identifiers in the closed range [min, max].
//
// Allocation rotates from the last allocated value instead of always
// restarting from the lowest free one, so an identifier that was just released
// is not handed out again right away. This keeps a late message that still
// carries the old identifier from being matched to its new owner.
type IdGenerator[T integer] struct {
	min, max T
	lastId   T
	usedIds  map[T]struct{}
	mtx      sync.Mutex
}

// NewIdGenerator returns a generator for identifiers in [min, max]. The first
// allocated identifier is min.
func NewIdGenerator[T integer](min, max T) *IdGenerator[T] {
	return &IdGenerator[T]{
		min:     min,
		max:     max,
		lastId:  max,
		usedIds: make(map[T]struct{}),
	}
}

func (g *IdGenerator[T]) Allocate() (T, error) {
	g.mtx.Lock()
	defer g.mtx.Unlock()

	if g.min > g.max {
		return 0, fmt.Errorf("invalid id range: min %v is greater than max %v", g.min, g.max)
	}

	id := g.lastId
	for {
		if id >= g.max {
			id = g.min
		} else {
			id++
		}

		if _, exists := g.usedIds[id]; !exists {
			g.usedIds[id] = struct{}{}
			g.lastId = id
			return id, nil
		}

		// back at the last allocated id: every id in the range is in use
		if id == g.lastId {
			return 0, fmt.Errorf("id pool [%v, %v] exhausted", g.min, g.max)
		}
	}
}

func (g *IdGenerator[T]) Release(id T) error {
	g.mtx.Lock()
	defer g.mtx.Unlock()

	if _, exists := g.usedIds[id]; !exists {
		return fmt.Errorf("attempting to release id %v that is not allocated", id)
	}
	delete(g.usedIds, id)
	return nil
}
