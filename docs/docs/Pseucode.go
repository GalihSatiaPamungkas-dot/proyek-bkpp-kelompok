PROGRAM SISTEM_INVENTORI_TOKO

KAMUS
    KONSTANTA MAKS_BARANG : integer = 50
    KONSTANTA BATAS_MENIPIS : integer = 5

    nama_barang     : array [0..MAKS_BARANG-1] of string
    kategori_barang : array [0..MAKS_BARANG-1] of string
    stok_barang     : array [0..MAKS_BARANG-1] of integer
    harga_barang    : array [0..MAKS_BARANG-1] of real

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
        Tampilkan menu:
            1. Input atau tambah barang
            2. Lihat daftar dan rekap inventori
            3. Update stok barang
            4. Keluar

        INPUT pilihan

        IF pilihan = 1 THEN
            IF jumlah_item >= MAKS_BARANG THEN
                Tampilkan "Kapasitas penuh"
            ELSE
                INPUT nama_baru
                INPUT kategori_baru
                INPUT stok_baru
                INPUT harga_baru

                IF stok_baru < 0 OR harga_baru < 0 THEN
                    Tampilkan "Stok dan harga tidak boleh negatif"
                ELSE
                    nama_barang[jumlah_item] <- nama_baru
                    kategori_barang[jumlah_item] <- kategori_baru
                    stok_barang[jumlah_item] <- stok_baru
                    harga_barang[jumlah_item] <- harga_baru
                    jumlah_item <- jumlah_item + 1

                    Tampilkan "Barang berhasil ditambahkan"
                ENDIF
            ENDIF

        ELSE IF pilihan = 2 THEN
            IF jumlah_item = 0 THEN
                Tampilkan "Belum ada data barang"
            ELSE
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
                    ELSE IF stok_barang[i] <= BATAS_MENIPIS THEN
                        status <- "MENIPIS"
                        jumlah_menipis <- jumlah_menipis + 1
                    ELSE
                        status <- "AMAN"
                    ENDIF

                    Tampilkan nama_barang[i], kategori_barang[i], stok_barang[i],
          harga_barang[i], nilai_item, status
                ENDFOR

                Tampilkan jumlah_item
                Tampilkan jumlah_habis
                Tampilkan jumlah_menipis
                Tampilkan harga_tertinggi
                Tampilkan total_nilai
            ENDIF

        ELSE IF pilihan = 3 THEN
            IF jumlah_item = 0 THEN
                Tampilkan "Belum ada barang untuk diupdate"
            ELSE
                INPUT target
                ditemukan <- false

                FOR i <- 0 TO jumlah_item - 1 DO
                    IF nama_barang[i] = target THEN
                        ditemukan <- true
                        Tampilkan stok_barang[i]
                        INPUT perubahan

                        IF stok_barang[i] + perubahan < 0 THEN
                            Tampilkan "Stok akhir tidak boleh kurang dari 0"
                        ELSE
                            stok_barang[i] <- stok_barang[i] + perubahan
                            Tampilkan stok_barang[i]
                        ENDIF

                        HENTIKAN perulangan pencarian
                    ENDIF
                ENDFOR

                IF ditemukan = false THEN
                    Tampilkan "Barang tidak ditemukan"
                ENDIF
            ENDIF

        ELSE IF pilihan = 4 THEN
            jalan <- false
            Tampilkan "Program selesai"

        ELSE
            Tampilkan "Pilihan tidak valid"
        ENDIF
    ENDWHILE

ENDPROGRAM
