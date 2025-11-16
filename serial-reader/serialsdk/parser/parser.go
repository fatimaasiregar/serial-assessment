package parser

import (
    "encoding/json"
    "fmt"
)

// Struktur data hasil parsing
type ParsedData struct {
    Raw string `json:"raw"`
}

// ParseJSON menerima string (misal: "{...}") dan mengubahnya ke struct ParsedData
func ParseJSON(input string) (ParsedData, error) {
    var data ParsedData

    // Anda boleh ubah sesuai format JSON device sebenarnya
    err := json.Unmarshal([]byte(input), &data)
    if err != nil {
        // Jika datanya bukan JSON valid, tetap simpan raw agar tidak error
        data.Raw = input
        return data, fmt.Errorf("invalid JSON format")
    }

    return data, nil
}
