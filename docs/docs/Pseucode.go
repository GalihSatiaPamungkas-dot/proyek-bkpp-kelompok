PROGRAM SISTEM_INVENTORI_TOKO

KAMUS
    nama_barang     : array [0..49] of string
    kategori_barang : array [0..49] of string
    stok_barang     : array [0..49] of integer
    harga_barang    : array [0..49] of real

    jumlah_item       : integer
    pilihan           : integer
    i                 : integer
    jalan             : boolean
    nama_baru         : string
    kategori_baru     : string
    stok_baru         : integer
    harga_baru        : real
    target            : string
    perubahan         : integer
    ditemukan         : boolean
    nilai_item        : real
    total_nilai       : real
    harga_tertinggi   : real
    jumlah_menipis    : integer
    jumlah_habis      : integer
    status            : string

ALGORITMA
    jumlah_item <- 0
    jalan <- true

    WHILE jalan = true DO
        Tampilkan menu 1..4
        INPUT pilihan

        IF pilihan = 1 THEN
            INPUT nama_baru, kategori_baru, stok_baru, harga_baru
            nama_barang[jumlah_item] <- nama_baru
            kategori_barang[jumlah_item] <- kategori_baru
            stok_barang[jumlah_item] <- stok_baru
            harga_barang[jumlah_item] <- harga_baru
            jumlah_item <- jumlah_item + 1

        ELSE IF pilihan = 2 THEN
            total_nilai <- 0
            harga_tertinggi <- 0
            jumlah_menipis <- 0
            jumlah_habis <- 0

            FOR i <- 0 TO jumlah_item - 1 DO
                nilai_item <- stok_barang[i] * harga_barang[i]
                total_nilai <- total_nilai + nilai_item

                IF i = 0 OR harga_barang[i] > harga_tertinggi THEN
                    harga_tertinggi <- harga_barang[i]
                ENDIF

                IF stok_barang[i] = 0 THEN
                    status <- "HABIS"
                    jumlah_habis <- jumlah_habis + 1
                ELSE IF stok_barang[i] <= 5 THEN
                    status <- "MENIPIS"
                    jumlah_menipis <- jumlah_menipis + 1
                ELSE
                    status <- "AMAN"
                ENDIF

                Tampilkan nama_barang[i], kategori_barang[i], stok_barang[i], harga_barang[i], nilai_item, status
            ENDFOR

            Tampilkan jumlah_item, jumlah_habis, jumlah_menipis, harga_tertinggi, total_nilai

        ELSE IF pilihan = 3 THEN
            INPUT target
            ditemukan <- false

            FOR i <- 0 TO jumlah_item - 1 DO
                IF nama_barang[i] = target THEN
                    ditemukan <- true
                    INPUT perubahan
                    stok_barang[i] <- stok_barang[i] + perubahan
                    Tampilkan stok_barang[i]
                    HENTIKAN perulangan pencarian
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
