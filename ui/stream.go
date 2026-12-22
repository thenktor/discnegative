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

// streamItems loads one batch and then waits until loadMore requests the
// next. The iterator is used by only this goroutine. done cancels waiting;
// generation and route checks prevent late batches from reaching the UI.
func (m *Model) streamItems[T any](route string, generation int, iterator mediaprovider.MediaIterator[T], apply func(items []*T, appendItems bool)) {
	stream := &streamControl{done: make(chan struct{}), more: make(chan struct{}, 1)}
	m.extras.activeStream = stream
	go func() {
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
			appendItems := !first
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
