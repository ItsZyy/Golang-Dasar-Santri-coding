# Bab 11 — Struct

Dokumentasi praktik Golang Dasar Bab 11 dari SantriKoding. Pada bab ini, saya mempelajari penggunaan `struct` dalam bahasa Go untuk membuat tipe data sendiri yang dapat mengelompokkan beberapa field dengan tipe data berbeda ke dalam satu kesatuan.

## Materi yang Dipelajari

### 1. Struct Dasar

**File:** `01-struct-dasar.go`

Mempelajari cara membuat tipe data struct menggunakan keyword `type` dan `struct`, kemudian menentukan beberapa field dengan tipe data yang berbeda.

Materi yang dipraktikkan:
- Membuat tipe data struct bernama `Taruna`.
- Menentukan field seperti Nama, Umur, Jurusan, dan Tingkat.
- Membuat variabel menggunakan tipe struct.
- Mengisi nilai field menggunakan struct literal.
- Mengakses nilai setiap field menggunakan tanda titik (`.`).

**Screenshot:** `screenshots/01-struct-dasar.png`

### 2. Variabel Struct

**File:** `02-variabel-struct.go`

Mempelajari cara mendeklarasikan variabel dengan tipe struct terlebih dahulu, kemudian mengisi nilai setiap field secara terpisah.

Materi yang dipraktikkan:
- Mendeklarasikan variabel menggunakan keyword `var`.
- Mengisi field struct satu per satu.
- Mengakses nilai field menggunakan tanda titik (`.`).
- Memahami zero value pada field yang belum diberi nilai.

**Screenshot:** `screenshots/02-variabel-struct.png`

### 3. Struct Literal

**File:** `03-struct-literal.go`

Mempelajari penggunaan struct literal untuk membuat beberapa objek dengan tipe struct yang sama, tetapi memiliki nilai field yang berbeda.

Materi yang dipraktikkan:
- Membuat objek struct sekaligus mengisi nilai field.
- Menggunakan nama field saat memberikan nilai.
- Membuat beberapa variabel dengan tipe struct yang sama.
- Memahami bahwa setiap objek struct dapat menyimpan data yang berbeda.

**Screenshot:** `screenshots/03-struct-literal.png`

### 4. Nested Struct

**File:** `04-nested-struct.go`

Mempelajari konsep nested struct, yaitu penggunaan sebuah struct sebagai field di dalam struct lainnya. Konsep ini berguna untuk mengelompokkan data berdasarkan bagian atau kategori tertentu.

Materi yang dipraktikkan:
- Membuat beberapa struct dengan tanggung jawab data yang berbeda.
- Menggunakan struct `Identitas` dan `Pendidikan` sebagai field pada struct `Taruna`.
- Mengisi nilai nested struct menggunakan struct literal.
- Mengakses field yang berada di dalam struct lain menggunakan tanda titik secara berurutan.

**Screenshot:** `screenshots/04-nested-struct.png`

### 5. Pointer Struct

**File:** `05-pointer-struct.go`

Mempelajari penggunaan pointer pada struct untuk mengubah nilai field melalui sebuah fungsi tanpa harus mengembalikan seluruh objek struct.

Materi yang dipraktikkan:
- Menggunakan pointer sebagai parameter fungsi.
- Memahami penggunaan operator `&` untuk mengambil alamat memori variabel.
- Menggunakan pointer untuk mengakses dan mengubah field struct.
- Membuat fungsi untuk menaikkan tingkat taruna.
- Mengamati perubahan nilai struct sebelum dan sesudah fungsi dijalankan.

**Screenshot:** `screenshots/05-pointer-struct.png`

## Ringkasan Materi

| Konsep | Keterangan |
|---|---|
| Struct | Membuat tipe data sendiri dengan beberapa field |
| Variabel Struct | Mendeklarasikan dan mengisi field struct |
| Struct Literal | Membuat objek struct sekaligus mengisi nilainya |
| Nested Struct | Menggunakan struct di dalam struct lainnya |
| Pointer Struct | Mengubah nilai field struct melalui pointer |

## Menjalankan Program

Pastikan Go sudah terpasang pada perangkat. Setiap source code dapat dijalankan secara terpisah menggunakan perintah berikut:

```bash
go run 01-struct-dasar.go
go run 02-variabel-struct.go
go run 03-struct-literal.go
go run 04-nested-struct.go
go run 05-pointer-struct.go
```

## Referensi

- [SantriKoding — Belajar Golang Dasar 11: Struct](https://santrikoding.com/belajar-golang-dasar-11-struct)

---

Dokumentasi ini dibuat sebagai bagian dari proses belajar Golang Dasar melalui praktik langsung, contoh kode, dan hasil eksekusi program.