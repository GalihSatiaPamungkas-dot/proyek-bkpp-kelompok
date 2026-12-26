PROGRAM INVENTORI TOKO

KAMUS
    KONSTANTA MAKS_BARANG : integer = 100

    TYPE Barang :
        kode  : string
        nama  : string
        harga : real
        stok  : integer

    daftar_barang : array [0..MAKS_BARANG-1] of Barang
    jumlah_barang : integer
    pilihan       : integer
    i             : integer
    kode_cari     : string
    ketemu        : boolean
    berjalan      : boolean

ALGORITMA
    jumlah_barang <- 0
    berjalan <- true

    WHILE berjalan = true DO
        OUTPUT "1. Tambah barang"
        OUTPUT "2. Lihat semua barang"
        OUTPUT "3. Cari barang"
        OUTPUT "0. Keluar"
        INPUT pilihan

        IF pilihan = 1 THEN
            OUTPUT "Fitur tambah barang akan dijalankan"

        ELSE IF pilihan = 2 THEN
            IF jumlah_barang = 0 THEN
                OUTPUT "Belum ada barang"
            ELSE
                FOR i <- 0 TO jumlah_barang - 1 DO
                    OUTPUT daftar_barang[i].kode
                    OUTPUT daftar_barang[i].nama
                    OUTPUT daftar_barang[i].harga
                    OUTPUT daftar_barang[i].stok
                ENDFOR
            ENDIF

        ELSE IF pilihan = 3 THEN
            OUTPUT "Masukkan kode barang yang dicari"
            INPUT kode_cari
            ketemu <- false

            FOR i <- 0 TO jumlah_barang - 1 DO
                IF daftar_barang[i].kode = kode_cari THEN
                    OUTPUT daftar_barang[i].nama
                    OUTPUT daftar_barang[i].harga
                    OUTPUT daftar_barang[i].stok
                    ketemu <- true
                ENDIF
            ENDFOR

            IF ketemu = false THEN
                OUTPUT "Barang tidak ditemukan"
            ENDIF

        ELSE IF pilihan = 0 THEN
            berjalan <- false

        ELSE
            OUTPUT "Pilihan tidak valid"
        ENDIF
    ENDWHILE

    OUTPUT "Program selesai"
ENDPROGRAM
