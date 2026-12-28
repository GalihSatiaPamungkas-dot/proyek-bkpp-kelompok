PROGRAM SISTEM_INVENTORI_TOKO

KAMUS
    namaBarang     : array [0..49] of string
    kategoriBarang : array [0..49] of string
    stokBarang     : array [0..49] of integer
    hargaBarang    : array [0..49] of real

    jumlahItem     : integer
    jalan          : boolean
    pilihan        : integer
    nama           : string
    kategori       : string
    stok           : integer
    harga          : real
    totalNilai     : real
    hargaTertinggi : real
    jumlahMenipis  : integer
    jumlahHabis    : integer
    nilaiItem      : real
    status         : string
    target         : string
    perubahan      : integer
    ditemukan      : boolean
    i              : integer

ALGORITMA
    jumlahItem <- 0
    jalan <- true

    WHILE jalan = true DO
        Tampilkan menu 1..4
        INPUT pilihan

        IF pilihan = 1 THEN
            INPUT nama, kategori, stok, harga
            namaBarang[jumlahItem] <- nama
            kategoriBarang[jumlahItem] <- kategori
            stokBarang[jumlahItem] <- stok
            hargaBarang[jumlahItem] <- harga
            jumlahItem <- jumlahItem + 1

        ELSE IF pilihan = 2 THEN
            totalNilai <- 0
            hargaTertinggi <- 0
            jumlahMenipis <- 0
            jumlahHabis <- 0

            FOR i <- 0 TO jumlahItem - 1 DO
                nilaiItem <- stokBarang[i] * hargaBarang[i]
                totalNilai <- totalNilai + nilaiItem

                IF i = 0 OR hargaBarang[i] > hargaTertinggi THEN
                    hargaTertinggi <- hargaBarang[i]
                ENDIF

                status <- "AMAN"
                IF stokBarang[i] = 0 THEN
                    status <- "HABIS"
                    jumlahHabis <- jumlahHabis + 1
                ELSE IF stokBarang[i] <= 5 THEN
                    status <- "MENIPIS"
                    jumlahMenipis <- jumlahMenipis + 1
                ENDIF

                Tampilkan i + 1, namaBarang[i], kategoriBarang[i], stokBarang[i], hargaBarang[i], nilaiItem, status
            ENDFOR

            Tampilkan jumlahItem, jumlahHabis, jumlahMenipis, hargaTertinggi, totalNilai

        ELSE IF pilihan = 3 THEN
            INPUT target
            ditemukan <- false

            FOR i <- 0 TO jumlahItem - 1 DO
                IF namaBarang[i] = target THEN
                    ditemukan <- true
                    INPUT perubahan
                    stokBarang[i] <- stokBarang[i] + perubahan
                    Tampilkan namaBarang[i], stokBarang[i]
                    BREAK
                ENDIF
            ENDFOR

            IF ditemukan = false THEN
                Tampilkan "Barang tidak ditemukan."
            ENDIF

        ELSE IF pilihan = 4 THEN
            jalan <- false
            Tampilkan "Program selesai."

        ELSE
            Tampilkan "Pilihan tidak valid."
        ENDIF
    ENDWHILE

ENDPROGRAM
