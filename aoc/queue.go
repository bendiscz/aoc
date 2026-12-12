package aoc

const (
	initQueueChunk = 1024
	maxQueueChunk  = 1024 * 1024
)

type Queue[T any] struct {
	h, t   int
	l, cs  int
	chunks [][]T
}

func (q *Queue[T]) Len() int {
	if len(q.chunks) == 0 {
		return 0
	}
	return q.l - q.h + q.t
}

func (q *Queue[T]) Push(v T) {
	if q.chunks == nil {
		q.cs = initQueueChunk
		q.chunks = make([][]T, 1)
		q.chunks[0] = make([]T, q.cs)
	}

	chunk := q.chunks[len(q.chunks)-1]
	if q.t == len(chunk) {
		q.l += len(chunk)
		if len(q.chunks) >= 2 && q.cs < maxQueueChunk {
			q.cs *= 2
		}
		chunk = make([]T, q.cs)
		q.chunks = append(q.chunks, chunk)
		q.t = 0
	}

	chunk[q.t] = v
	q.t++
}

func (q *Queue[T]) Pop() T {
	if q.chunks == nil || len(q.chunks) == 1 && q.h == q.t {
		panic("queue underflow")
	}

	v := q.chunks[0][q.h]
	q.h++
	if q.h == len(q.chunks[0]) {
		if len(q.chunks) == 1 {
			q.h, q.t = 0, 0
		} else {
			q.l -= len(q.chunks[0])
			chunks := make([][]T, len(q.chunks)-1)
			copy(chunks, q.chunks[1:])
			q.chunks = chunks
			q.h = 0
		}
	}

	return v
}
