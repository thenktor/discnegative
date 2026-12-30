package ui

import (
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

const streamPageSize = 100

func (m *Model) watchLoadMore(state *mygoUI.ScrollState) {
	mygoUI.Watch(func() bool {
		return m.extras.hasMore.Get() && !m.loading.Get() && state.MaxY() > 0 && state.Y() >= state.MaxY()-800
	}, func(nearEnd, _ bool) {
		if nearEnd {
			m.loadMore()
		}
	})
}

func (m *Model) cancelStream() {
	if stream := m.extras.activeStream; stream != nil {
		close(stream.done)
		m.extras.activeStream = nil
	}
}

func (m *Model) loadMore() {
	stream := m.extras.activeStream
	if stream == nil || !m.extras.hasMore.Peek() || m.loading.Peek() {
		return
	}
	m.loading.Set(true)
	select {
	case stream.more <- struct{}{}:
	default:
	}
}

type streamOptions struct {
	skip             int
	appendFirst      bool
	preserveControls bool
	filterAction     bool
}

// streamItems loads one batch and then waits until loadMore requests the
// next. The iterator is used by only this goroutine. done cancels waiting;
// generation and route checks prevent late batches from reaching the UI.
func (m *Model) streamItems[T any](route string, generation int, iterator mediaprovider.MediaIterator[T], apply func(items []*T, appendItems bool)) {
	m.streamItemsWithOptions(route, generation, iterator, streamOptions{}, apply)
}

// streamItemsWithOptions can resume a restored page. skip advances past the
// items already in the snapshot and appendFirst keeps those items visible
// while the iterator catches up.
func (m *Model) streamItemsWithOptions[T any](route string, generation int, iterator mediaprovider.MediaIterator[T], opts streamOptions, apply func(items []*T, appendItems bool)) {
	stream := &streamControl{done: make(chan struct{}), more: make(chan struct{}, 1)}
	m.extras.activeStream = stream
	go func() {
		for skipped := 0; skipped < opts.skip; skipped++ {
			select {
			case <-stream.done:
				return
			default:
			}
			if iterator.Next() == nil {
				m.post(func() {
					if generation != m.loadGeneration || m.route.Peek() != route {
						return
					}
					apply(nil, opts.appendFirst)
					m.extras.hasMore.Set(false)
					m.loading.Set(false)
					if m.extras.activeStream == stream {
						m.extras.activeStream = nil
					}
					m.savePageState(route)
				})
				return
			}
		}

		first := true
		for {
			batch := make([]*T, 0, streamPageSize)
			finished := false
			for len(batch) < streamPageSize {
				select {
				case <-stream.done:
					return
				default:
				}
				item := iterator.Next()
				if item == nil {
					finished = true
					break
				}
				batch = append(batch, item)
			}
			page := batch
			appendItems := opts.appendFirst || !first
			finishedPage := finished
			m.post(func() {
				if generation != m.loadGeneration || m.route.Peek() != route {
					return
				}
				apply(page, appendItems)
				m.extras.hasMore.Set(!finishedPage)
				m.loading.Set(false)
				if finishedPage && m.extras.activeStream == stream {
					m.extras.activeStream = nil
				}
				m.savePageState(route)
			})
			if finished {
				return
			}
			first = false
			select {
			case <-stream.more:
			case <-stream.done:
				return
			}
		}
	}()
}
