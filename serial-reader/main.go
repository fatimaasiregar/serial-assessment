package main

import (
    "fmt"
    "log"
    "net/http"

    "serial-reader/serialsdk/sdk"
    "serial-reader/handlers"
)

func main() {
    fmt.Println("Starting Serial Reader API...")

    // Buat instance SDK
    readerSDK := sdk.NewSDK("COM3", 9600)

    // Buat handler API
    api := handlers.NewAPIHandler(readerSDK)

    // Routing endpoint
    http.HandleFunc("/status", api.Status)
    http.HandleFunc("/last-data", api.GetLastData)
    http.HandleFunc("/start", api.StartReader)
    http.HandleFunc("/stop", api.StopReader)

    log.Println("Server running on :8080")
    err := http.ListenAndServe(":8080", nil)
    if err != nil {
        log.Fatal("Server error:", err)
    }
}
