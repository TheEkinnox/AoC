package utility

type Queue[T any] struct {
	values []T
}

func (queue *Queue[T]) Push(val T) {
	queue.values = append(queue.values, val)
}

func (queue *Queue[T]) Pop() (out T) {
	out = queue.values[0]
	queue.values = queue.values[1:]
	return
}

func (queue *Queue[T]) Peek() *T {
	return &queue.values[0]
}

func (queue *Queue[T]) GetSize() int {
	return len(queue.values)
}

func (queue *Queue[T]) IsEmpty() bool {
	return queue.GetSize() == 0
}
