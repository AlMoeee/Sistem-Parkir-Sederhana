package main

import "fmt"

func main() {
	var totalPendapatan int
	var lanjut bool = true
	var jumlahTransaksi int
	jumlahTransaksi = 0
	totalPendapatan = 0
	
	for lanjut == true {
		var jenisKendaraan, durasi, tarifPerJam, tarif, biayaTambahan, totalBayar int
		var namaKendaraan string
		var valid bool
		var jawab string

		
		fmt.Println("=== SISTEM PARKIR SEDERHANA ===")
		fmt.Println("1. Motor    - Rp2000/jam")
		fmt.Println("2. Mobil    - Rp5000/jam")
		fmt.Println("3. Truk/Bus - Rp10000/jam")

		valid = false
		for valid == false {
			fmt.Print("Pilih kendaraan (1/2/3): ")
			fmt.Scan(&jenisKendaraan)

			if jenisKendaraan == 1 {
				namaKendaraan = "Motor"
				tarifPerJam = 2000
				valid = true
			} else if jenisKendaraan == 2 {
				namaKendaraan = "Mobil"
				tarifPerJam = 5000
				valid = true
			} else if jenisKendaraan == 3 {
				namaKendaraan = "Truk/Bus"
				tarifPerJam = 10000
				valid = true
			} else {
				fmt.Println("Pilihan salah! Masukkan 1, 2, atau 3.")
			}
		}

		valid = false
		for valid == false {
			fmt.Print("Durasi parkir (1-24 jam): ")
			fmt.Scan(&durasi)

			if durasi <= 0 || durasi > 24 {
				fmt.Println("Durasi salah! Harus antara 1-24 jam.")
			} else {
				valid = true
			}
		}

		tarif = tarifPerJam * durasi
		totalBayar = int(tarif) + biayaTambahan

		totalPendapatan = totalPendapatan + totalBayar
		jumlahTransaksi = jumlahTransaksi + 1

		fmt.Println("--------------------------------")
		fmt.Println("Jenis Kendaraan : " + namaKendaraan)
		fmt.Println("Durasi Parkir   :", durasi, "jam")
		fmt.Println("Tarif           : Rp", tarif)
		fmt.Println("Biaya Tambahan  : Rp", int(biayaTambahan))
		fmt.Println("Total Bayar     : Rp", int(totalBayar))
		fmt.Println("--------------------------------")

		fmt.Print("Transaksi lagi? (y/n): ")
		fmt.Scan(&jawab)
		if jawab == "y" || jawab == "Y" {
			lanjut = true
		} else {
			lanjut = false
		}
	}

	fmt.Println("=== REKAP AKHIR ===")
	fmt.Println("Jumlah Transaksi :", jumlahTransaksi)
	fmt.Println("Total Pendapatan : Rp", int(totalPendapatan))
}
