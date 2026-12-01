## 09. Pointer Golang

Praktik pembelajaran mengenai penggunaan pointer dalam bahasa pemrograman Go (Golang).

### Materi Praktik

1. **Deklarasi Pointer** — Mengenal pointer sebagai variabel yang menyimpan alamat memori dari variabel lain. Menggunakan operator `&` untuk mengambil alamat variabel dan mendeklarasikan pointer dengan tipe data tertentu.
2. **Mengakses Nilai Pointer** — Menggunakan operator `*` (dereferencing) untuk mengakses nilai yang tersimpan pada alamat memori yang ditunjuk oleh pointer.
3. **Fungsi Tanpa Pointer** — Memahami bagaimana fungsi menerima salinan nilai variabel sehingga perubahan yang dilakukan di dalam fungsi tidak memengaruhi variabel aslinya.
4. **Pointer dan Fungsi** — Menggunakan pointer sebagai parameter fungsi agar fungsi dapat mengubah nilai variabel asli melalui alamat memorinya.
5. **Pointer Default (new)** — Membuat pointer menggunakan fungsi bawaan `new()` yang mengalokasikan memori untuk tipe data tertentu dan mengembalikan pointer dengan nilai awal (zero value).

### Source Code

Setiap materi memiliki file source code masing-masing:

- `01-deklarasi-pointer.go`
- `02-mengakses-nilai-pointer.go`
- `03-fungsi-tanpa-pointer.go`
- `04-pointer-dan-fungsi.go`
- `05-pointer-default.go`

### Dokumentasi Praktik

| No. | Materi | Screenshot |
|---|---|---|
| 1 | Deklarasi Pointer | `01-deklarasi-pointer.png` |
| 2 | Mengakses Nilai Pointer | `02-mengakses-nilai-pointer.png` |
| 3 | Fungsi Tanpa Pointer | `03-fungsi-tanpa-pointer.png` |
| 4 | Pointer dan Fungsi | `04-pointer-dan-fungsi.png` |
| 5 | Pointer Default (new) | `05-pointer-default.png` |

### Konsep Penting

| Operator / Fungsi | Kegunaan |
|---|---|
| `&` | Mengambil alamat memori suatu variabel |
| `*` | Mendeklarasikan tipe pointer atau mengakses nilai yang ditunjuk pointer |
| `new()` | Mengalokasikan memori dan mengembalikan pointer ke zero value |

### Referensi

[Belajar Golang Dasar #9: Pointer — SantriKoding](https://santrikoding.com/belajar-golang-dasar-9-pointer)