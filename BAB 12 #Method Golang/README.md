## 12 Method

hasil praktik Golang Dasar Bab 12 dari SantriKoding. Pembahasan kali ini berfokus pada method, yaitu fungsi yang dimiliki oleh suatu tipe data. Melalui method, sebuah struct dapat menjalankan operasi tertentu berdasarkan data yang tersimpan di dalamnya.

## Materi yang Dipelajari

### 1. Method Sederhana

**File**: 01-method-sederhana.go

Mengenal pembuatan method yang menggunakan receiver untuk menghubungkan sebuah fungsi dengan tipe struct. Method yang telah dibuat dapat digunakan melalui objek dari struct tersebut.

Materi yang dipraktikkan:
- Mendefinisikan struct Kucing sebagai tipe data.
- Membuat field Nama, Warna, dan Umur untuk menyimpan informasi.
- Menambahkan method Perkenalan() dengan value receiver.
- Menentukan receiver sebagai penghubung method dengan struct.
- Menjalankan method melalui variabel yang telah dibuat.
- Menggunakan fmt.Printf untuk menampilkan informasi objek.

**Screenshot**: screenshots/01-method-sederhana.png

### 2. Method dengan Return Value

**File**: 02-method-return-value.go

Membahas method yang menghasilkan nilai setelah menjalankan suatu proses. Hasil dari method tersebut dapat dikembalikan menggunakan return, kemudian dimanfaatkan oleh bagian program lainnya.

Materi yang dipraktikkan:
- Mendefinisikan struct Tanaman dengan beberapa field.
- Menambahkan field Nama, Tinggi, dan Pertumbuhan.
- Membuat method TinggiSetelahSebulan() dengan hasil bertipe int.
- Mengembalikan hasil proses perhitungan menggunakan return.
- Menyimpan nilai hasil pemanggilan method ke dalam variabel.
- Menampilkan hasil perhitungan pertumbuhan tanaman.

**Screenshot**: screenshots/02-method-return-value.png

### 3. Value Receiver

**File**: 03-value-receiver.go

Memahami cara kerja value receiver yang menggunakan salinan objek struct ketika sebuah method dijalankan. Dengan mekanisme ini, perubahan nilai yang dilakukan di dalam method hanya berlaku pada salinannya.

Materi yang dipraktikkan:
- Membuat struct Kendaraan dengan field Merek dan Warna.
- Mendefinisikan method UbahWarna() menggunakan value receiver.
- Melakukan perubahan nilai field dari dalam method.
- Menampilkan kondisi objek sebelum dan sesudah method dijalankan.
- Membandingkan hasil perubahan di dalam method dengan nilai objek aslinya.
- Memahami karakteristik value receiver dalam pengolahan data struct.


**Screenshot**: screenshots/03-value-receiver.png

### 4. Pointer Receiver

**File**: 04-pointer-receiver.go

Mempelajari cara menggunakan pointer pada receiver agar sebuah method dapat memperbarui isi struct secara langsung. Dengan pointer receiver, perubahan yang dilakukan tidak hanya berlaku pada salinan, tetapi juga tersimpan pada objek aslinya.

Materi yang dipraktikkan:
- Mendefinisikan struct Persediaan dengan field NamaBarang dan Jumlah.
- Membuat method TambahStok() dengan pointer receiver.
- Menggunakan simbol * untuk menunjukkan receiver berupa pointer.
- Menambahkan jumlah stok melalui method yang telah dibuat.
- Memperbarui nilai field Jumlah pada objek struct.
- Memeriksa hasil perubahan jumlah stok setelah method dipanggil.

**Screenshot**: screenshots/04-pointer-receiver.png

## Ringkasan Materi

| Konsep | Keterangan |
|---|---|
| Method | Fungsi yang menjadi bagian dari suatu tipe data melalui receiver |
| Receiver | Menentukan tipe data yang terhubung dengan sebuah method |
| Return Value | Nilai yang dihasilkan dan dikembalikan oleh method |
| Value Receiver | Menggunakan salinan objek ketika method dijalankan |
| Pointer Receiver | Menggunakan alamat objek sehingga perubahan dapat diterapkan pada data asli |

## Menjalankan Program

Untuk mencoba setiap materi, buka terminal pada folder tempat source code disimpan. Selanjutnya, jalankan file program menggunakan perintah berikut:

```bash
go run 01-method-sederhana.go
go run 02-method-return-value.go
go run 03-value-receiver.go
go run 04-pointer-receiver.go
```

## Referensi 

https://santrikoding.com/belajar-golang-dasar-12-method

---

Dokumentasi ini disusun sebagai catatan hasil pembelajaran Golang Dasar Bab 12.