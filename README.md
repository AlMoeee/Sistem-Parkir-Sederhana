<img width="568" height="1698" alt="PARKIR SEDERHANA" src="https://github.com/user-attachments/assets/01af3f5c-b87d-4cd0-bd84-6456bb22b5f4" />

PROGRAM PARKIR SEDERHANA 

	Program SistemParkirSederhana
	kamus
    	totalPendapatan, biayaTambahan, totalBayar : integer
    	jumlahTransaksi, jenisKendaraan, tarifPerJam, durasi, tarif : integer
    	namaKendaraan, jawab : string
    	lanjut, valid : boolean
		
	algoritma
    	totalPendapatan <- 0
    	jumlahTransaksi <- 0
    	lanjut <- true

    	while (lanjut = true) do
        	output("=== SISTEM PARKIR SEDERHANA ===")
        	output("1. Motor - Rp2000/jam")
        	output("2. Mobil - Rp5000/jam")
        	output("3. Truk/Bus - Rp10000/jam")

        	valid <- false
        	while (valid = false) do
            	input(jenisKendaraan)
            	if (jenisKendaraan = 1) then
                	namaKendaraan <- "Motor"
                	tarifPerJam <- 2000
                	valid <- true
            	else if (jenisKendaraan = 2) then
                	namaKendaraan <- "Mobil"
                	tarifPerJam <- 5000
                	valid <- true
            	else if (jenisKendaraan = 3) then
                	namaKendaraan <- "Truk/Bus"
                	tarifPerJam <- 10000
                	valid <- true
            	else
                	output("Pilihan salah! Masukkan 1, 2, atau 3.")
            	endif
        	endwhile

        	valid <- false
        	while (valid = false) do
            	input(durasi)
            	if (durasi <= 0 or durasi > 24) then
                	output("Durasi salah! Harus antara 1-24 jam.")
            	else
                	valid <- true
            	endif
        	endwhile

        	tarif <- tarifPerJam * durasi

        	if (durasi > 5) then
            	biayaTambahan <- tarif * 0.10
        	else
            	biayaTambahan <- 0
        	endif

        	totalBayar <- tarif + biayaTambahan
        	totalPendapatan <- totalPendapatan + totalBayar
        	jumlahTransaksi <- jumlahTransaksi + 1

        	output(namaKendaraan, durasi, tarif, biayaTambahan, totalBayar)

        	input(jawab)
        	if (jawab = "y" or jawab = "Y") then
            	lanjut <- true
        	else
            	lanjut <- false
        	endif
    	endwhile

    	output(jumlahTransaksi, totalPendapatan)
	endprogram
