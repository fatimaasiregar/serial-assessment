Serial SDK - Queue
Deskripsi:

Program ini adalah contoh implementasi queue (antrian) sederhana menggunakan bahasa Golang.
Program menampilkan operasi dasar queue seperti:
Enqueue → Menambahkan elemen ke antrian.
Dequeue → Menghapus elemen paling depan dari antrian.
Peek → Melihat elemen paling depan tanpa menghapusnya.
Contoh ini juga bisa menjadi dasar untuk pengolahan data dari serial port di proyek Serial SDK kamu.

Jalankan program:
go run main.go

Output Contoh

Saat program dijalankan, output yang dihasilkan adalah:

Setelah Enqueue 10, 20, 30:
10 20 30 
Peek: 10
Dequeue: 10
Setelah Dequeue:
20 30 

Struktur Program:
main.go → File utama berisi implementasi queue dan contoh penggunaannya.

Fitur:
Menambahkan elemen ke queue (Enqueue).
Menghapus elemen dari queue (Dequeue).
Melihat elemen teratas (Peek).
Menampilkan seluruh elemen dalam queue.

