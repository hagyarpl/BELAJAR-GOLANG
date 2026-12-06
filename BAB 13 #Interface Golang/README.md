## 13  Interface

praktik Golang Dasar Bab 13 yang dipelajari melalui tutorial SantriKoding. Pada materi ini, saya mempelajari konsep interface di Go, yaitu fitur yang digunakan untuk menentukan method yang harus dimiliki oleh suatu tipe data. Dengan interface, kode program dapat dibuat lebih fleksibel dan dapat digunakan oleh berbagai tipe struct.

## Materi yang Dipelajari

### 1. Interface Dasar

**File:** 01-interface-dasar.go

Mempelajari dasar pembuatan interface dan cara menghubungkannya dengan beberapa struct. Sebuah struct dapat dianggap sudah memenuhi interface apabila memiliki method yang sesuai dengan ketentuan di dalam interface tersebut.

Materi yang dipraktikkan:
- Membuat interface dengan nama BisaTerbang.
- Menentukan method Terbang() pada interface.
- Membuat struct Burung dan Pesawat.
- Menambahkan method Terbang() pada masing-masing struct.
- Menggunakan beberapa struct dengan satu tipe interface.
- Memahami bahwa Go tidak memerlukan keyword implements untuk menerapkan interface.

**Screenshot**: screenshots/01-interface-dasar.png

### 2. Menggunakan Interface

**File**: 02-menggunakan-interface.go

Mempelajari penerapan interface pada parameter fungsi. Dengan cara ini, fungsi dapat digunakan untuk menerima objek dari struct yang berbeda, asalkan struct tersebut mempunyai method yang sesuai dengan interface.

Materi yang dipraktikkan:
- Membuat interface bernama AlatMusik.
- Menentukan method Mainkan() di dalam interface.
- Membuat struct Gitar dan Drum.
- Membuat method Mainkan() untuk kedua struct.
- Membuat fungsi TampilkanMusik() dengan parameter interface.
- Menjalankan fungsi yang sama menggunakan objek dari struct berbeda.
- Memahami bagaimana interface membuat fungsi lebih fleksibel.

**Screenshot**: screenshots/02-menggunakan-interface.png

### 3. Empty Interface

**File**: 03-empty-interface.go

Mempelajari empty interface (interface{}) yang dapat menampung nilai dari berbagai tipe data. Pada materi ini juga dipelajari cara mengenali tipe data yang tersimpan menggunakan type assertion dan type switch.

Materi yang dipraktikkan:
- Mengenal konsep empty interface (interface{}).
- Membuat fungsi TampilkanData() dengan parameter empty interface.
- Mengirimkan beberapa jenis data, seperti string, integer, float, dan boolean.
- Menerapkan type assertion untuk mengambil nilai sesuai tipe datanya.
- Menggunakan type switch untuk mengetahui tipe data yang diterima.
- Memahami fungsi empty interface dalam menangani beragam tipe data.

**Screenshot**: screenshots/03-empty-interface.png

## Ringkasan Materi

| Konsep | Keterangan |
|---|---|
| Interface | Kumpulan deklarasi method yang belum memiliki implementasi |
| Implementasi Interfsce | Struct memenuhi interface jika mempunyai method yang sesuai |
| Interface sebagai Parameter | Memungkinkan fungsi menerima objek dari berbagai struct yang memenuhi interface |
| Empty Interface | Interface yang dapat menampung nilai dari berbagai tipe data |
| Type Assertion | Digunakan untuk mengambil nilai berdasarkan tipe data tertentu |
| Type Switch | Digunakan untuk mengetahui tipe data yang tersimpan di dalam interface |

## Menjalankan Program

Sebelum menjalankan program, pastikan bahasa Go sudah terpasang. Setiap file dapat dieksekusi secara terpisah melalui terminal menggunakan perintah berikut:

```bash
go run 01-interface-dasar.go
go run 02-menggunakan-interface.go
go run 03-empty-interface.go
```

## Referensi

https://santrikoding.com/belajar-golang-dasar-13-interface

Dokumentasi ini disusun sebagai catatan pembelajaran Golang Dasar melalui pengerjaan contoh program, pemahaman materi, dan pengamatan hasil eksekusi kode.