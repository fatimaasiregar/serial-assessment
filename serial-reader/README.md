📡 Serial Reader SDK – Golang

SDK sederhana untuk membaca data dari serial port, memprosesnya, dan menyediakan API agar developer lain dapat menggunakannya dengan mudah.

🚀 Fitur Utama:

Membuka dan membaca port serial (COM).
Mendukung pembacaan data realtime.
Parsing pesan JSON dari perangkat.
Menyimpan data terakhir yang diterima.

Menyediakan HTTP API:

/status – cek status SDK
/start – mulai membaca port
/stop – hentikan pembacaan
/last-data – ambil data terakhir

📁 Struktur Folder
serial-reader/
│── main.go
│── handlers/
│   └── api.go
│── serialsdk/
│   ├── reader/
│   │   └── reader.go
│   ├── parser/
│   │   └── parser.go
│   └── sdk/
│       └── sdk.go
└── go.mod

▶ Cara Menjalankan:
Install dependency
go mod tidy

Jalankan program:
go run main.go

Akses API:

Status
GET http://localhost:8080/status

Data terakhir
GET http://localhost:8080/last-data

Mulai pembacaan
POST http://localhost:8080/start

Hentikan pembacaan
POST http://localhost:8080/stop

🔌 Catatan Serial Port

Pastikan port sesuai perangkat Anda, contoh:
readerSDK := sdk.NewSDK("COM3", 9600)

👨‍💻 Contoh Output /last-data
{
  "last_data": "..."
}

🛠 Teknologi yang Digunakan

Go 1.21+

github.com/tarm/serial

📦 Circular Queue (Bonus Task)

Termasuk implementasi lengkap Circular Queue:
Enqueue
Dequeue
Peek
IsFull / IsEmpty
O(1) per operasi