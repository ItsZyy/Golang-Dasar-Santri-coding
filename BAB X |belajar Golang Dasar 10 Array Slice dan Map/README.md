# Bab 10 — Array, Slice, dan Map

Dokumentasi praktik Golang Dasar Bab 10 dari SantriKoding. Pada bab ini, saya mempelajari tiga jenis struktur data yang tersedia di Go, yaitu Array, Slice, dan Map.

## Materi yang Dipelajari

### 1. Array

Array merupakan struktur data yang digunakan untuk menyimpan sekumpulan data dengan tipe yang sama. Array memiliki ukuran tetap yang ditentukan ketika deklarasi.

**File:** `01-deklarasi-array.go`

Materi yang dipraktikkan:
- Mendeklarasikan array menggunakan tipe data tertentu.
- Menentukan ukuran array.
- Memahami penggunaan indeks untuk mengakses elemen array.
- Memahami bahwa indeks array dimulai dari `0`.

**Screenshot:** `screenshots/01-deklarasi-array.png`

### 2. Slice

Slice merupakan struktur data yang mirip dengan array, tetapi memiliki ukuran yang lebih fleksibel. Slice dapat digunakan untuk menyimpan sekumpulan data dengan tipe yang sama tanpa harus menentukan ukuran tetap seperti array.

**File:** `02-deklarasi-slice.go`

Materi yang dipraktikkan:
- Mendeklarasikan slice.
- Menginisialisasi slice dengan beberapa nilai.
- Mengakses elemen slice menggunakan indeks.
- Memahami perbedaan dasar antara array dan slice.

**Screenshot:** `screenshots/02-deklarasi-slice.png`

### 3. Map

Map merupakan struktur data yang menyimpan pasangan data dalam bentuk key-value. Setiap nilai dapat diakses menggunakan key sebagai identitasnya.

**File:** `03-deklarasi-map.go`

Materi yang dipraktikkan:
- Mendeklarasikan map dengan tipe data key dan value.
- Menginisialisasi map dengan beberapa pasangan key-value.
- Mengakses nilai berdasarkan key.
- Memahami penggunaan map untuk menyimpan data berdasarkan identitas tertentu.

**Screenshot:** `screenshots/03-deklarasi-map.png`

## Perbedaan Array, Slice, dan Map

| Struktur Data | Karakteristik |
|---|---|
| Array | Ukuran tetap dan menggunakan indeks |
| Slice | Ukuran fleksibel dan menggunakan indeks |
| Map | Menyimpan pasangan key-value |

## Menjalankan Program

Pastikan Go sudah terpasang pada perangkat. Setiap file dapat dijalankan secara terpisah menggunakan perintah berikut:

```bash
go run 01-deklarasi-array.go
go run 02-deklarasi-slice.go
go run 03-deklarasi-map.go
```

## Referensi

- [SantriKoding — Belajar Golang Dasar 10: Array, Slice, dan Map](https://santrikoding.com/belajar-golang-dasar-10-array-slice-dan-map)

---

Dokumentasi ini dibuat sebagai bagian dari proses belajar Golang Dasar, dengan praktik langsung melalui contoh kode dan hasil eksekusi program.