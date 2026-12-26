package main

import "fmt"

func main() {
	var namaBarang [50]string
	var kategoriBarang [50]string
	var stokBarang [50]int
	var hargaBarang [50]float64

	jumlahItem := 0
	jalan := true

	for jalan {
		fmt.Println()
		fmt.Println("=== MAIN MENU INVENTORI TOKO ===")
		fmt.Println("1. Input / Tambah Barang")
		fmt.Println("2. Lihat Daftar & Rekap Inventori")
		fmt.Println("3. Update Stok Barang")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu (1-4): ")

		var pilihan int
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			if jumlahItem >= 50 {
				fmt.Println("Kapasitas penuh.")
				continue
			}

			var nama, kategori string
			var stok int
			var harga float64

			fmt.Print("Nama barang (tanpa spasi): ")
			fmt.Scan(&nama)
			fmt.Print("Kategori: ")
			fmt.Scan(&kategori)
			fmt.Print("Jumlah stok: ")
			fmt.Scan(&stok)
			fmt.Print("Harga satuan: ")
			fmt.Scan(&harga)

			if stok < 0 || harga < 0 {
				fmt.Println("Stok dan harga tidak boleh negatif.")
				continue
			}

			namaBarang[jumlahItem] = nama
			kategoriBarang[jumlahItem] = kategori
			stokBarang[jumlahItem] = stok
			hargaBarang[jumlahItem] = harga
			jumlahItem++
			fmt.Println("Barang berhasil ditambahkan.")
		} else if pilihan == 2 {
			if jumlahItem == 0 {
				fmt.Println("Belum ada data barang.")
			} else {
				var totalNilai, hargaTertinggi float64
				jumlahMenipis := 0
				jumlahHabis := 0

				fmt.Println()
				fmt.Println("--- DAFTAR & STATUS BARANG ---")
				for i := 0; i < jumlahItem; i++ {
					nilaiItem := float64(stokBarang[i]) * hargaBarang[i]
					totalNilai += nilaiItem

					if i == 0 || hargaBarang[i] > hargaTertinggi {
						hargaTertinggi = hargaBarang[i]
					}

					status := "AMAN"
					if stokBarang[i] == 0 {
						status = "HABIS"
						jumlahHabis++
					} else if stokBarang[i] <= 5 {
						status = "MENIPIS"
						jumlahMenipis++
					}

					fmt.Println(i+1, namaBarang[i], "[", kategoriBarang[i], "]", "| Stok:", stokBarang[i], "| Harga:", hargaBarang[i], "| Nilai:", nilaiItem, "| Status:", status)
				}

				fmt.Println()
				fmt.Println("--- RINGKASAN INVENTORI ---")
				fmt.Println("Total jenis barang :", jumlahItem)
				fmt.Println("Barang habis       :", jumlahHabis)
				fmt.Println("Barang menipis     :", jumlahMenipis)
				fmt.Println("Harga tertinggi    :", hargaTertinggi)
				fmt.Println("Total nilai stok   :", totalNilai)
			}
		} else if pilihan == 3 {
			if jumlahItem == 0 {
				fmt.Println("Belum ada barang untuk diupdate.")
			} else {
				var target string
				var perubahan int
				ditemukan := false

				fmt.Print("Masukkan nama barang: ")
				fmt.Scan(&target)

				for i := 0; i < jumlahItem; i++ {
					if namaBarang[i] == target {
						ditemukan = true
						fmt.Println("Stok saat ini", namaBarang[i], ":", stokBarang[i])
						fmt.Print("Perubahan stok (misal -2 atau 10): ")
						fmt.Scan(&perubahan)

						if stokBarang[i]+perubahan < 0 {
							fmt.Println("Stok akhir tidak boleh kurang dari 0.")
						} else {
							stokBarang[i] += perubahan
							fmt.Println("Stok baru", namaBarang[i], ":", stokBarang[i])
						}
						break
					}
				}

				if ditemukan == false {
					fmt.Println("Barang tidak ditemukan.")
				}
			}
		} else if pilihan == 4 {
			jalan = false
			fmt.Println("Program selesai.")
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
