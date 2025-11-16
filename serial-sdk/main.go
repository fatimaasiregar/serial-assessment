package main

import (
    "fmt"
    "serial-sdk/circularqueue"
)

func main() {
    q := circularqueue.NewcircularQueue(5)

    q.Enqueue(10)
    q.Enqueue(20)
    q.Enqueue(30)

    fmt.Println("Setelah Enqueue 10, 20, 30:")
    fmt.Println(q.DataToString())

    value, err := q.Peek()
    if err == nil {
        fmt.Println("Peek:", value)
    } else {
        fmt.Println("Error:", err)
    }

    removed, err := q.Dequeue()
    if err == nil {
        fmt.Println("Dequeue:", removed)
    } else {
        fmt.Println("Error:", err)
    }

    fmt.Println("Setelah Dequeue:")
    fmt.Println(q.DataToString())
}
