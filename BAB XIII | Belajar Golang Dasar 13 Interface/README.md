# Bab 13 — Interface

Dokumentasi praktik Golang Dasar Bab 13 dari SantriKoding. Pada bab ini, saya mempelajari penggunaan interface dalam bahasa Go untuk mendefinisikan kumpulan method yang dapat diimplementasikan oleh berbagai tipe data. Interface memungkinkan program menjadi lebih fleksibel, modular, dan tidak bergantung pada tipe data tertentu.

## Materi yang Dipelajari

### 1. Interface Dasar

**File:** `01-interface-dasar.go`

Mempelajari cara membuat interface yang berisi definisi method, kemudian mengimplementasikannya melalui beberapa struct. Dalam Go, implementasi interface dilakukan secara otomatis selama struct memiliki method yang sesuai dengan definisi interface.

Materi yang dipraktikkan:
- Membuat interface bernama `BisaTerbang`.
- Mendefinisikan method `Terbang()` di dalam interface.
- Membuat struct `Burung` dan `Pesawat`.
- Mengimplementasikan method `Terbang()` pada masing-masing struct.
- Menggunakan beberapa struct melalui tipe interface yang sama.
- Memahami implementasi interface secara otomatis tanpa keyword `implements`.

**Screenshot:** `screenshots/01-interface-dasar.png`

### 2. Menggunakan Interface

**File:** `02-menggunakan-interface.go`

Mempelajari cara menggunakan interface sebagai parameter fungsi sehingga sebuah fungsi dapat menerima berbagai tipe struct selama memiliki method yang sesuai dengan interface tersebut.

Materi yang dipraktikkan:
- Membuat interface bernama `AlatMusik`.
- Mendefinisikan method `Mainkan()` di dalam interface.
- Membuat struct `Gitar` dan `Drum`.
- Mengimplementasikan method `Mainkan()` pada masing-masing struct.
- Membuat fungsi `TampilkanMusik()` dengan parameter bertipe interface.
- Memanggil satu fungsi menggunakan objek dari struct yang berbeda.
- Memahami fleksibilitas interface dalam penggunaan fungsi.

**Screenshot:** `screenshots/02-menggunakan-interface.png`

### 3. Empty Interface

**File:** `03-empty-interface.go`

Mempelajari penggunaan empty interface (`interface{}`) yang dapat menerima berbagai jenis tipe data. Selain itu, dipraktikkan juga penggunaan type assertion dan type switch untuk memeriksa serta mengetahui tipe data yang tersimpan di dalam interface.

Materi yang dipraktikkan:
- Memahami konsep empty interface (`interface{}`).
- Membuat fungsi `TampilkanData()` yang menerima parameter bertipe interface kosong.
- Mengirimkan berbagai tipe data seperti string, integer, float, dan boolean.
- Menggunakan type assertion untuk mengambil nilai berdasarkan tipe data tertentu.
- Menggunakan type switch untuk memeriksa tipe data.
- Memahami penggunaan empty interface untuk menangani berbagai tipe data.

**Screenshot:** `screenshots/03-empty-interface.png`

## Ringkasan Materi

| Konsep | Keterangan |
|---|---|
| Interface | Kumpulan definisi method tanpa implementasi |
| Implementasi Interface | Struct secara otomatis memenuhi interface jika memiliki method yang sesuai |
| Interface sebagai Parameter | Memungkinkan fungsi menerima berbagai tipe data yang memenuhi interface |
| Empty Interface | Interface yang dapat menerima berbagai jenis tipe data |
| Type Assertion | Mengambil nilai dari interface berdasarkan tipe data tertentu |
| Type Switch | Memeriksa tipe data yang tersimpan di dalam interface |

## Menjalankan Program

Pastikan Go sudah terpasang pada perangkat. Setiap source code dapat dijalankan secara terpisah menggunakan perintah berikut:

```bash
go run 01-interface-dasar.go
go run 02-menggunakan-interface.go
go run 03-empty-interface.go
```

## Referensi

- [SantriKoding — Belajar Golang Dasar 13: Interface](https://santrikoding.com/belajar-golang-dasar-13-interface)

---

Dokumentasi ini dibuat sebagai bagian dari proses belajar Golang Dasar melalui praktik langsung, contoh kode, dan hasil eksekusi program.