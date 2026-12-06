## 10 Array, Slice dan Map Golang
hasil pembelajaran Golang Dasar Bab 10 dari SantriKoding. Dalam materi ini, saya mempelajari cara penggunaan Array, Slice, dan Map sebagai struktur data untuk menyimpan serta mengelola sekumpulan nilai dalam program Go.

## Materi yang Dipelajari

### 1. Array

   Array adalah tipe struktur data yang dapat menampung beberapa elemen dengan jenis data yang sama. Jumlah elemen di dalam array ditentukan sejak awal dan tidak dapat diubah.

  File: 01-deklarasi-array.go

  Materi yang dipraktikkan:
- Membuat array dengan tipe data yang telah ditentukan.
- Menetapkan jumlah elemen dalam sebuah array.
- Mengambil dan menampilkan data berdasarkan indeks.
- Mengenali urutan indeks array yang dimulai dari angka 0.

Screenshot: screenshots/01-deklarasi-array.png

### 2. Slice

Slice merupakan pengembangan dari array yang memungkinkan penyimpanan data dengan jumlah elemen yang dapat bertambah atau berkurang. Penggunaannya lebih fleksibel karena tidak memerlukan ukuran tetap ketika dibuat.

File: 02-deklarasi-slice.go

Materi yang dipraktikkan:
- Membuat slice dengan tipe data tertentu.
- Mengisi slice menggunakan beberapa elemen.
- Menampilkan isi slice berdasarkan indeks.
- Mempelajari perbedaan karakteristik slice dengan array.

Screenshot: screenshots/02-deklarasi-slice.png

### 3. Map

Map adalah struktur data yang digunakan untuk menyimpan informasi berdasarkan pasangan key dan value. Setiap data memiliki key sebagai penanda sehingga nilai dapat ditemukan melalui key tersebut.

File: 03-deklarasi-map.go

Materi yang dipraktikkan:
- Membuat map dengan menentukan tipe key dan value.
- Memasukkan beberapa data ke dalam map.
- Mengambil informasi menggunakan key yang sesuai.
- Memahami cara map mengelompokkan data berdasarkan pasangan key-value.

Screenshot: screenshots/03-deklarasi-map.png

## Perbedaan Array, Slice, dan Map

| Struktur Data | Karakteristik |
|---|---|
| Array | Menampung elemen dengan jumlah tetap dan diakses menggunakan indeks |
| Slice | Menyimpan elemen secara lebih fleksibel dan menggunakan indeks |
| Map |Mengelola data menggunakan pasangan key dan value |

## Menjalankan Program

Untuk mencoba setiap materi, buka terminal pada folder tempat file program disimpan. Jalankan masing-masing file menggunakan perintah berikut.

```bash
go run 01-deklarasi-array.go
go run 02-deklarasi-slice.go
go run 03-deklarasi-map.go
```

## Referensi

https://santrikoding.com/belajar-golang-dasar-10-array-slice-dan-map

----

Dokumentasi ini disusun sebagai catatan pembelajaran dan hasil praktik Golang Dasar Bab 10. Melalui materi ini, saya dapat memahami penggunaan beberapa struktur data dasar dalam menyimpan dan mengakses informasi di dalam program.