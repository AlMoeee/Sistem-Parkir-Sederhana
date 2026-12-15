PROGRAM SistemParkirSederhana

DEKLARASI
    totalPendapatan, biayaTambahan, totalBayar : real
    lanjut, valid : boolean
    jumlahTransaksi, jenisKendaraan, durasi, tarifPerJam, tarif : integer
    namaKendaraan, jawab : string

ALGORITMA
    lanjut <- true
    jumlahTransaksi <- 0
    totalPendapatan <- 0

    WHILE lanjut = true DO
        biayaTambahan <- 0

        OUTPUT("=== SISTEM PARKIR SEDERHANA ===")
        OUTPUT("1. Motor    - Rp2000/jam")
        OUTPUT("2. Mobil    - Rp5000/jam")
        OUTPUT("3. Truk/Bus - Rp10000/jam")

        // Validasi pilihan kendaraan
        valid <- false
        WHILE valid = false DO
            OUTPUT("Pilih kendaraan (1/2/3): ")
            INPUT(jenisKendaraan)

            IF jenisKendaraan = 1 THEN
                namaKendaraan <- "Motor"
                tarifPerJam <- 2000
                valid <- true
            ELSE IF jenisKendaraan = 2 THEN
                namaKendaraan <- "Mobil"
                tarifPerJam <- 5000
                valid <- true
            ELSE IF jenisKendaraan = 3 THEN
                namaKendaraan <- "Truk/Bus"
                tarifPerJam <- 10000
                valid <- true
            ELSE
                OUTPUT("Pilihan salah! Masukkan 1, 2, atau 3.")
            ENDIF
        ENDWHILE

        // Validasi durasi parkir
        valid <- false
        WHILE valid = false DO
            OUTPUT("Durasi parkir (1-24 jam): ")
            INPUT(durasi)

            IF durasi <= 0 OR durasi > 24 THEN
                OUTPUT("Durasi salah! Harus antara 1-24 jam.")
            ELSE
                valid <- true
            ENDIF
        ENDWHILE

        // Perhitungan tarif dan rekap transaksi
        tarif <- tarifPerJam * durasi
        totalBayar <- real(tarif) + biayaTambahan

        totalPendapatan <- totalPendapatan + totalBayar
        jumlahTransaksi <- jumlahTransaksi + 1

        // Cetak struk transaksi
        OUTPUT("--------------------------------")
        OUTPUT("Jenis Kendaraan : ", namaKendaraan)
        OUTPUT("Durasi Parkir   : ", durasi, " jam")
        OUTPUT("Tarif           : Rp ", tarif)
        OUTPUT("Biaya Tambahan  : Rp ", integer(biayaTambahan))
        OUTPUT("Total Bayar     : Rp ", integer(totalBayar))
        OUTPUT("--------------------------------")

        // Konfirmasi lanjut transaksi
        OUTPUT("Transaksi lagi? (y/n): ")
        INPUT(jawab)
        IF jawab = "y" OR jawab = "Y" THEN
            lanjut <- true
        ELSE
            lanjut <- false
        ENDIF
    ENDWHILE

    // Cetak rekap akhir
    OUTPUT("=== REKAP AKHIR ===")
    OUTPUT("Jumlah Transaksi : ", jumlahTransaksi)
    OUTPUT("Total Pendapatan : Rp ", integer(totalPendapatan))
ENDPROGRAM
