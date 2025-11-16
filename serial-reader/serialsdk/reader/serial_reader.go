package reader

import (
    "bufio"
    "fmt"

    "github.com/tarm/serial"
)

// OpenPort membuka port serial berdasarkan COM dan baudrate
func OpenPort(portName string, baudRate int) (*serial.Port, error) {
    config := &serial.Config{
        Name: portName,
        Baud: baudRate,
    }

    port, err := serial.OpenPort(config)
    if err != nil {
        return nil, fmt.Errorf("failed to open port %s: %w", portName, err)
    }

    return port, nil
}

// ReadFromPort membaca data dari port secara realtime (print saja)
func ReadFromPort(port *serial.Port) {
    scanner := bufio.NewScanner(port)

    for scanner.Scan() {
        line := scanner.Text()
        fmt.Println("Received:", line)
    }

    if err := scanner.Err(); err != nil {
        fmt.Println("Error while reading from port:", err)
    }
}

// ReadWithCallback membaca data dan mengirim ke SDK
func ReadWithCallback(port *serial.Port, callback func(string)) {
    scanner := bufio.NewScanner(port)

    for scanner.Scan() {
        line := scanner.Text()
        callback(line) // kirim ke SDK
    }

    if err := scanner.Err(); err != nil {
        fmt.Println("Error while reading (callback):", err)
    }
}
