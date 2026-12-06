## 09 Pointer Golang
praktik pembelajaran mengenai konsep pointer, penggunaan alamat memori, serta penerapannya dalam fungsi pada bahasa pemrograman Go (Golang).

## Materi Praktik
1. **Deklarasi Pointer** — Mempelajari cara membuat pointer untuk menyimpan alamat memori dari suatu variabel menggunakan operator &.
2. **Mengakses Nilai Pointer** — Memahami penggunaan operator * untuk mengambil atau mengubah nilai dari alamat memori yang ditunjuk oleh pointer.
3. **Fungsi Tanpa Pointer** — Memahami cara kerja fungsi yang menerima salinan nilai variabel sehingga perubahan di dalam fungsi tidak mengubah nilai variabel aslinya.
4. **Pointer dan Fungsi** — Mempelajari penggunaan pointer sebagai parameter fungsi agar dapat mengubah nilai variabel asli.
5. **Pointer Default (new)** — Memahami penggunaan fungsi new() untuk membuat pointer yang menunjuk pada memori dengan nilai awal (zero value).

## Source Code

Setiap materi memiliki file source code masing-masing:

- `deklarasi-pointer.go`
- `mengakses-nilai-pointer.go`
- `fungsi-tanpa-pointer.go`
- `pointer-dan-fungsi.go`
- `pointer-default.go`

## Dokumentasi Praktik

| No. | Materi | Screenshot |
|---|---|---|---|
| 1 | Deklarasi Pointer | `01-deklarasi-pointer.png`|
| 2 | Mengakses Nilai Pointer | `02-mengakses-nilai-pointer.png`|
| 3 | Fungsi Tanpa Pointer | `03-fungsi-tanpa-pointer.png`|
| 4 | Pointer dan Fungsi |`04-pointer-dan-fungsi.png`|
| 5 | Pointer Default (new)| `05-pointer-default,png`|

## Konsep Penting

| Operator / Fungsi | Kegunaan |
|---|---|
| `%` | Digunakan untuk mendapatkan alamat memori dari sebuah variabel |
| `*` | Digunakan untuk mengakses nilai yang berada pada alamat pointer atau menentukan 
        tipe pointer |
| `new()` | Digunakan untuk membuat pointer baru dengan nilai awal (zero value) |
## Referensi
https://santrikoding.com/belajar-golang-dasar-9-pointer