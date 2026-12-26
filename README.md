# Project BKPP Kelompok 3

Project Mata Kuliah Berpikir Komputasional dan Pengenalan Pemrograman (BKPP)

Di sini kami atas nama **Kelompok 3** dengan anggota:
1. Muhammad Rabi Zahran Diaz
2. Galih Satia Pamungkas

mempersembahkan proyek mata kuliah BKPP kami dengan topik **Inventori Toko**.

## Deskripsi
Aplikasi ini membantu pengguna mencatat data barang, mengelola stok, dan menghitung nilai inventori toko secara sederhana melalui terminal/CLI menggunakan bahasa Go.

## Fitur
- **Input / Tambah Barang**: Mencatat nama barang, kategori, jumlah stok, dan harga satuan (maksimal 50 jenis barang, dengan validasi stok dan harga tidak boleh negatif).
- **Lihat Daftar & Rekap Inventori**: Menampilkan seluruh barang beserta nilai stok per item, status stok (`AMAN`, `MENIPIS` untuk stok <= 5, dan `HABIS` untuk stok 0), harga tertinggi, dan total nilai inventori.
- **Update Stok Barang**: Mencari barang berdasarkan nama lalu menambah atau mengurangi stok (mencegah stok akhir kurang dari 0).
- **Menu Interaktif**: Berjalan terus dalam perulangan *main menu* sampai pengguna memilih keluar.

## Cara Menjalankan
1. Pastikan Go sudah terpasang di komputer.
2. Buka terminal di folder proyek ini.
3. Jalankan perintah:
   ```bash
   go run main.go
