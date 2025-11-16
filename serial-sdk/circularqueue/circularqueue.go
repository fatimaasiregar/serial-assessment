package circularqueue

import (
    "errors"
    "fmt"
)

type circularQueue struct {
    data     []int
    front    int
    rear     int
    size     int
    capacity int
}

func NewcircularQueue(capacity int) *circularQueue {
    return &circularQueue{
        data:     make([]int, capacity),
        front:    0,
        rear:     -1,
        size:     0,
        capacity: capacity,
    }
}

func (q *circularQueue) Enqueue(value int) error {
    if q.size == q.capacity {
        return errors.New("queue is full")
    }
    q.rear = (q.rear + 1) % q.capacity
    q.data[q.rear] = value
    q.size++
    return nil
}

func (q *circularQueue) Dequeue() (int, error) {
    if q.size == 0 {
        return 0, errors.New("queue is empty")
    }
    value := q.data[q.front]
    q.front = (q.front + 1) % q.capacity
    q.size--
    return value, nil
}

func (q *circularQueue) Peek() (int, error) {
    if q.size == 0 {
        return 0, errors.New("queue is empty")
    }
    return q.data[q.front], nil
}

func (q *circularQueue) DataToString() string {
    if q.size == 0 {
        return "Queue is empty"
    }

    result := ""
    index := q.front

    for i := 0; i < q.size; i++ {
        result += fmt.Sprintf("%d ", q.data[index])
        index = (index + 1) % q.capacity
    }

    return result
}
