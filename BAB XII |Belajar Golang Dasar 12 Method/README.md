# Bab 12 — Method

Dokumentasi praktik Golang Dasar Bab 12 dari SantriKoding. Pada bab ini, saya mempelajari penggunaan method dalam bahasa Go, yaitu fungsi yang terhubung dengan tipe data tertentu, seperti struct. Method memungkinkan sebuah struct memiliki fungsi atau kemampuan sendiri untuk mengolah dan mengakses data yang dimilikinya.

## Materi yang Dipelajari

### 1. Method Sederhana

**File:** `01-method-sederhana.go`

Mempelajari cara membuat method sederhana yang terhubung dengan sebuah struct menggunakan receiver. Method dapat dipanggil secara langsung melalui variabel yang menggunakan tipe struct tersebut.

Materi yang dipraktikkan:
- Membuat tipe data struct bernama `Kucing`.
- Menentukan field Nama, Warna, dan Umur.
- Membuat method `Perkenalan()` menggunakan value receiver.
- Menghubungkan method dengan struct melalui receiver.
- Memanggil method menggunakan variabel struct.
- Menampilkan informasi objek menggunakan `fmt.Printf`.

**Screenshot:** `screenshots/01-method-sederhana.png`

### 2. Method dengan Return Value

**File:** `02-method-return-value.go`

Mempelajari penggunaan method yang dapat mengembalikan sebuah nilai menggunakan keyword `return`. Nilai yang dikembalikan dapat ditampung ke dalam variabel untuk digunakan kembali.

Materi yang dipraktikkan:
- Membuat tipe data struct bernama `Tanaman`.
- Menentukan field Nama, Tinggi, dan Pertumbuhan.
- Membuat method `TinggiSetelahSebulan()` dengan return value bertipe `int`.
- Menggunakan keyword `return` untuk mengembalikan hasil perhitungan.
- Memanggil method dan menyimpan hasilnya ke dalam variabel.
- Menampilkan hasil perhitungan tinggi tanaman.

**Screenshot:** `screenshots/02-method-return-value.png`

### 3. Value Receiver

**File:** `03-value-receiver.go`

Mempelajari konsep value receiver, yaitu method yang menerima salinan dari nilai struct. Perubahan yang dilakukan di dalam method tidak akan memengaruhi data asli karena method bekerja menggunakan salinan objek.

Materi yang dipraktikkan:
- Membuat tipe data struct bernama `Kendaraan`.
- Menentukan field Merek dan Warna.
- Membuat method `UbahWarna()` menggunakan value receiver.
- Mengubah nilai field struct dari dalam method.
- Mengamati perbedaan nilai struct sebelum dan sesudah method dipanggil.
- Memahami bahwa perubahan pada value receiver tidak memengaruhi objek aslinya.

**Screenshot:** `screenshots/03-value-receiver.png`

### 4. Pointer Receiver

**File:** `04-pointer-receiver.go`

Mempelajari penggunaan pointer receiver untuk mengubah nilai field struct secara langsung. Berbeda dengan value receiver, pointer receiver menerima alamat dari objek sehingga perubahan yang dilakukan melalui method akan memengaruhi data aslinya.

Materi yang dipraktikkan:
- Membuat tipe data struct bernama `Persediaan`.
- Menentukan field NamaBarang dan Jumlah.
- Membuat method `TambahStok()` menggunakan pointer receiver.
- Menggunakan tanda `*` pada receiver untuk menerima pointer struct.
- Mengubah jumlah persediaan melalui method.
- Mengamati perubahan data asli setelah method dijalankan.

**Screenshot:** `screenshots/04-pointer-receiver.png`

## Ringkasan Materi

| Konsep | Keterangan |
|---|---|
| Method | Fungsi yang terhubung dengan tipe data tertentu |
| Receiver | Penghubung antara method dengan tipe data |
| Return Value | Mengembalikan nilai dari sebuah method |
| Value Receiver | Menerima salinan struct sehingga perubahan tidak memengaruhi data asli |
| Pointer Receiver | Menerima pointer struct sehingga dapat mengubah data asli |

## Menjalankan Program

Pastikan Go sudah terpasang pada perangkat. Setiap source code dapat dijalankan secara terpisah menggunakan perintah berikut:

```bash
go run 01-method-sederhana.go
go run 02-method-return-value.go
go run 03-value-receiver.go
go run 04-pointer-receiver.go
```

## Referensi

- [SantriKoding — Belajar Golang Dasar 12: Method](https://santrikoding.com/belajar-golang-dasar-12-method)

---

Dokumentasi ini dibuat sebagai bagian dari proses belajar Golang Dasar melalui praktik langsung, contoh kode, dan hasil eksekusi program.