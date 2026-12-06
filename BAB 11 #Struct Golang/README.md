## 11 Struct

pembelajaran Golang Dasar Bab 11 dari SantriKoding. Materi ini membahas penggunaan struct untuk membentuk tipe data baru yang dapat menampung berbagai informasi dengan tipe data berbeda dalam satu kelompok.

## Materi yang Dipelajari

### 1. Struct Dasar

**File**: 01-struct-dasar.go

Mengenal dasar pembuatan struct sebagai tipe data khusus yang memiliki beberapa field untuk menyimpan informasi tertentu.

Materi yang dipraktikkan:
- Mendefinisikan struct menggunakan keyword type dan struct.
- Menambahkan beberapa field seperti Nama, Umur, Jurusan, dan Tingkat.
- Membuat variabel berdasarkan tipe struct yang telah dibuat.
- Memberikan nilai pada field melalui struct literal.
- Menampilkan isi field dengan menggunakan operator titik (.).

**Screenshot**: screenshots/01-struct-dasar.png

### 2. Variabel Struct

**File**: 02-variabel-struct.go

Membahas proses pembuatan variabel struct dengan deklarasi terlebih dahulu, kemudian memberikan nilai pada masing-masing field sesuai kebutuhan.

Materi yang dipraktikkan:
- Mendeklarasikan variabel struct menggunakan keyword var.
- Memberikan nilai pada setiap field secara langsung.
- Mengambil data dari field menggunakan operator titik (.).
- Mengenali nilai bawaan atau zero value pada field yang belum diisi.

**Screenshot**: screenshots/02-variabel-struct.png

### 3. Struct Literal

**File**: 03-struct-literal.go

Mempelajari cara membuat objek struct dengan memberikan nilai pada field saat proses deklarasi. Cara ini memudahkan pembuatan beberapa objek dengan struktur yang sama.

Materi yang dipraktikkan:
- Membuat objek struct beserta nilai field-nya.
- Menuliskan nama field ketika memasukkan data.
- Mendeklarasikan beberapa objek dari satu tipe struct.
- Memahami perbedaan isi data pada setiap objek meskipun menggunakan tipe struct yang sama.

**Screenshot**: screenshots/03-struct-literal.png

### 4. Nested Struct

**File**: 04-nested-struct.go

Mempelajari penggunaan struct yang ditempatkan sebagai bagian dari struct lainnya. Dengan cara ini, data dapat disusun menjadi beberapa kelompok agar lebih terorganisir.

Materi yang dipraktikkan:
- Mendefinisikan beberapa struct untuk menyimpan informasi yang berbeda.
- Menggabungkan struct Identitas dan Pendidikan ke dalam struct Taruna.
- Memberikan nilai pada field yang terdapat di dalam nested struct.
- Mengakses data bertingkat menggunakan operator titik (.) secara berurutan.

**Screenshot**: screenshots/04-nested-struct.png

### 5. Pointer Struct

**File**: 05-pointer-struct.go

Mempelajari bagaimana pointer dapat digunakan bersama struct untuk melakukan perubahan pada nilai field melalui alamat memori objek tersebut.

Materi yang dipraktikkan:
- Mendeklarasikan parameter fungsi menggunakan pointer struct.
- Mengambil alamat variabel dengan operator &.
- Mengakses serta memperbarui nilai field melalui pointer.
- Membuat fungsi untuk mengubah tingkat taruna.
- Membandingkan kondisi data sebelum dan sesudah mengalami perubahan.

**Screenshot**: screenshots/05-pointer-struct.png

## Ringkasan Materi

| Konsep | Keterangan |
|---|---|
| Struct | Tipe data buatan yang terdiri dari beberapa field |
| Variabel Struct | Variabel yang dibuat berdasarkan tipe struct |
| Struct Literal | Cara membuat objek sekaligus menentukan nilai field-nya |
| Nested Struct | Susunan struct yang memiliki struct lain sebagai bagian di dalamnya |
| Pointer Struct | Penggunaan pointer untuk mengakses dan memperbarui data pada struct | 

## Menjalankan Program

Untuk menjalankan hasil praktik, buka terminal pada direktori tempat source code disimpan. Kemudian gunakan perintah berikut untuk mencoba setiap program:

```bash
go run 01-struct-dasar.go
go run 02-variabel-struct.go
go run 03-struct-literal.go
go run 04-nested-struct.go
go run 05-pointer-struct.go
```

## Referensi

https://santrikoding.com/belajar-golang-dasar-11-struct

----

Dokumentasi ini merupakan rangkuman kegiatan praktik Golang Dasar Bab 11. Seluruh materi dipelajari melalui pembuatan program sederhana untuk memahami cara mendefinisikan, menyusun, dan mengelola data menggunakan struct.