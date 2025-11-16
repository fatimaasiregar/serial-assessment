package serialsdk

import (
	"bufio"
	"fmt"
	"log"
	"time"

	"github.com/tarm/serial"
)

// Config for serial connection
type SerialConfig struct {
	PortName string
	BaudRate int
	Timeout  time.Duration
}

// SerialReader represents the serial port reader
type SerialReader struct {
	port *serial.Port
}

// NewSerialReader opens the serial port and returns a SerialReader
func NewSerialReader(cfg SerialConfig) (*SerialReader, error) {
	c := &serial.Config{
		Name:        cfg.PortName,
		Baud:        cfg.BaudRate,
		ReadTimeout: cfg.Timeout,
	}

	port, err := serial.OpenPort(c)
	if err != nil {
		return nil, fmt.Errorf("failed to open port: %w", err)
	}

	return &SerialReader{port: port}, nil
}

// StartReading reads messages line-by-line (raw)
func (sr *SerialReader) StartReading(handler func(line string)) {
	scanner := bufio.NewScanner(sr.port)

	log.Println("[SerialSDK] Listening for messages...")

	for scanner.Scan() {
		line := scanner.Text()
		handler(line)
	}

	if err := scanner.Err(); err != nil {
		log.Println("Serial read error:", err)
	}
}

// Close closes the serial port
func (sr *SerialReader) Close() error {
	return sr.port.Close()
}
