package sdk

import (
    "fmt"
    "sync"

    "serial-reader/serialsdk/parser"
    "serial-reader/serialsdk/reader"
)

type SDK struct {
    PortName  string
    BaudRate  int
    lastData  string
    isRunning bool
    lock      sync.Mutex
}

func NewSDK(portName string, baudRate int) *SDK {
    return &SDK{
        PortName: portName,
        BaudRate: baudRate,
    }
}

func (s *SDK) Start() error {
    if s.isRunning {
        return nil
    }

    s.isRunning = true

    fmt.Println("Opening serial port...")

    port, err := reader.OpenPort(s.PortName, s.BaudRate)
    if err != nil {
        return err
    }

    go reader.ReadWithCallback(port, func(raw string) {
        s.lock.Lock()
        defer s.lock.Unlock()

        s.lastData = raw

        parsed, err := parser.ParseJSON(raw)
        if err == nil {
            fmt.Println("PARSED:", parsed)
        } else {
            fmt.Println("RAW:", raw)
        }
    })

    return nil
}

func (s *SDK) Stop() {
    s.isRunning = false
}

func (s *SDK) GetLastData() string {
    s.lock.Lock()
    defer s.lock.Unlock()
    return s.lastData
}
