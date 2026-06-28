package main

import "fmt"

type mahasiswa struct {
	nim, nama, hari, matkul, dosen, lokasi       string
	sks, hari_ke, jmulai, mmulai, jakhir, makhir int
}

func data_default(data *[100]mahasiswa, n *int) {
	// Deklarasi semua variabel di awal secara formal dan simpel
	var i int

	data[0] = mahasiswa{nim: "101", nama: "Budi", hari: "Senin", matkul: "Alpro", sks: 4, dosen: "Pak_Eko", lokasi: "Ruang_A01", jmulai: 8, mmulai: 0}
	data[1] = mahasiswa{nim: "101", nama: "Budi", hari: "Selasa", matkul: "Matdis", sks: 3, dosen: "Pak_Tono", lokasi: "Ruang_A02", jmulai: 8, mmulai: 0}
	data[2] = mahasiswa{nim: "101", nama: "Budi", hari: "Rabu", matkul: "Kalkulus", sks: 4, dosen: "Bu_Siti", lokasi: "Ruang_B02", jmulai: 10, mmulai: 0}
	data[3] = mahasiswa{nim: "101", nama: "Budi", hari: "Kamis", matkul: "Tekom", sks: 3, dosen: "Pak_Rian", lokasi: "Ruang_E02", jmulai: 13, mmulai: 0}
	data[4] = mahasiswa{nim: "101", nama: "Budi", hari: "Jumat", matkul: "Inggris", sks: 2, dosen: "Ms_Jane", lokasi: "Ruang_D04", jmulai: 8, mmulai: 0}
	data[5] = mahasiswa{nim: "101", nama: "Budi", hari: "Sabtu", matkul: "Agama", sks: 2, dosen: "Pak_Ahmad", lokasi: "Ruang_E01", jmulai: 9, mmulai: 0}
	data[6] = mahasiswa{nim: "101", nama: "Budi", hari: "Jumat", matkul: "Jarkom", sks: 3, dosen: "Pak_Asep", lokasi: "Ruang_C01", jmulai: 13, mmulai: 0}
	data[7] = mahasiswa{nim: "102", nama: "Ani", hari: "Senin", matkul: "Alpro", sks: 4, dosen: "Pak_Eko", lokasi: "Ruang_A01", jmulai: 13, mmulai: 0}
	data[8] = mahasiswa{nim: "102", nama: "Ani", hari: "Selasa", matkul: "Fisika", sks: 3, dosen: "Pak_Bambang", lokasi: "Ruang_C03", jmulai: 13, mmulai: 30}
	data[9] = mahasiswa{nim: "102", nama: "Ani", hari: "Rabu", matkul: "Matdis", sks: 3, dosen: "Pak_Tono", lokasi: "Ruang_A02", jmulai: 13, mmulai: 0}
	data[10] = mahasiswa{nim: "102", nama: "Ani", hari: "Kamis", matkul: "Kimia", sks: 4, dosen: "Bu_Ambar", lokasi: "Ruang_B01", jmulai: 8, mmulai: 0}
	data[11] = mahasiswa{nim: "102", nama: "Ani", hari: "Jumat", matkul: "Statistik", sks: 3, dosen: "Bu_Endah", lokasi: "Ruang_C04", jmulai: 13, mmulai: 0}
	data[12] = mahasiswa{nim: "102", nama: "Ani", hari: "Sabtu", matkul: "Olahraga", sks: 2, dosen: "Pak_Gatot", lokasi: "Lapangan", jmulai: 7, mmulai: 0}
	data[13] = mahasiswa{nim: "102", nama: "Ani", hari: "Senin", matkul: "Pancasila", sks: 2, dosen: "Bu_Sri", lokasi: "Ruang_D01", jmulai: 8, mmulai: 0}
	data[14] = mahasiswa{nim: "103", nama: "Citra", hari: "Senin", matkul: "Jarkom", sks: 4, dosen: "Pak_Asep", lokasi: "Ruang_C01", jmulai: 13, mmulai: 0}
	data[15] = mahasiswa{nim: "103", nama: "Citra", hari: "Selasa", matkul: "PSD", sks: 3, dosen: "Pak_Deni", lokasi: "Ruang_C02", jmulai: 8, mmulai: 0}
	data[16] = mahasiswa{nim: "103", nama: "Citra", hari: "Rabu", matkul: "Basdat", sks: 4, dosen: "Bu_Mega", lokasi: "Ruang_Lab1", jmulai: 8, mmulai: 0}
	data[17] = mahasiswa{nim: "103", nama: "Citra", hari: "Kamis", matkul: "Pancasila", sks: 2, dosen: "Bu_Sri", lokasi: "Ruang_D01", jmulai: 8, mmulai: 0}
	data[18] = mahasiswa{nim: "103", nama: "Citra", hari: "Jumat", matkul: "Agama", sks: 2, dosen: "Pak_Ahmad", lokasi: "Ruang_E01", jmulai: 8, mmulai: 0}
	data[19] = mahasiswa{nim: "103", nama: "Citra", hari: "Sabtu", matkul: "Kewirausahaan", sks: 3, dosen: "Pak_Roni", lokasi: "Ruang_A03", jmulai: 8, mmulai: 0}
	data[20] = mahasiswa{nim: "103", nama: "Citra", hari: "Selasa", matkul: "Inggris", sks: 2, dosen: "Ms_Jane", lokasi: "Ruang_D04", jmulai: 13, mmulai: 0}
	data[21] = mahasiswa{nim: "103", nama: "Citra", hari: "Rabu", matkul: "Kalkulus", sks: 3, dosen: "Bu_Siti", lokasi: "Ruang_B02", jmulai: 14, mmulai: 0}
	data[22] = mahasiswa{nim: "104", nama: "Dedi", hari: "Senin", matkul: "Inggris", sks: 2, dosen: "Ms_Jane", lokasi: "Ruang_D04", jmulai: 14, mmulai: 0}
	data[23] = mahasiswa{nim: "104", nama: "Dedi", hari: "Selasa", matkul: "Matdis", sks: 3, dosen: "Pak_Tono", lokasi: "Ruang_A02", jmulai: 13, mmulai: 0}
	data[24] = mahasiswa{nim: "104", nama: "Dedi", hari: "Rabu", matkul: "Kalkulus", sks: 4, dosen: "Bu_Siti", lokasi: "Ruang_B02", jmulai: 14, mmulai: 0}
	data[25] = mahasiswa{nim: "104", nama: "Dedi", hari: "Kamis", matkul: "Alpro", sks: 4, dosen: "Pak_Eko", lokasi: "Ruang_A01", jmulai: 14, mmulai: 0}
	data[26] = mahasiswa{nim: "104", nama: "Dedi", hari: "Jumat", matkul: "Statistik", sks: 3, dosen: "Bu_Endah", lokasi: "Ruang_C04", jmulai: 8, mmulai: 0}
	data[27] = mahasiswa{nim: "104", nama: "Dedi", hari: "Sabtu", matkul: "Multiprog", sks: 4, dosen: "Pak_Lukman", lokasi: "Ruang_Lab2", jmulai: 8, mmulai: 0}

	*n = 28
	for i = 0; i < *n; i++ {
		data[i].jakhir = (data[i].jmulai*60 + data[i].mmulai + data[i].sks*60) / 60
		data[i].makhir = (data[i].jmulai*60 + data[i].mmulai + data[i].sks*60) % 60
	}
}

// fungsi untuk input data
func input_data(data *[100]mahasiswa, n *int) {
	var respon string = "1"
	var i int
	//input data
	for respon == "1" {
		i = *n
		fmt.Printf("\n╔══════════════════════════════════════════════════════════════════════╗\n║                    SILAHKAN INPUT DATA MAHASISWA                     ║\n╠══════════════════════════════════════════════════════════════════════╣\n║ Format: NIM │ Nama │ Hari │ Matkul │ SKS │ Dosen │ Lokasi │ Jam:Menit║\n╚══════════════════════════════════════════════════════════════════════╝\nINPUT DATA : ")
		fmt.Scan(&data[i].nim, &data[i].nama, &data[i].hari, &data[i].matkul, &data[i].sks, &data[i].dosen, &data[i].lokasi, &data[i].jmulai, &data[i].mmulai)

		//menetukan waktu akhir
		data[i].jakhir = (data[i].jmulai*60 + data[i].mmulai + data[i].sks*60) / 60
		data[i].makhir = (data[i].jmulai*60 + data[i].mmulai + data[i].sks*60) % 60

		//cek apakah jadwal bentrok dengan jadwal sebelumnya

		if !cek_bentrok(*data, *n+1, *n) {
			fmt.Printf("\nApakah Ada Data Yang Ingin Diinput lagi?\n╔════════════════════════════════════════╗\n│ %-3s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Input data baru lagi", "ANY", "Selesai / Kembali")
			fmt.Scan(&respon)
			(*n)++
		} else {
			data[i] = mahasiswa{}
			fmt.Scan(&respon)
		}

	}

	opsi_utama(*data, *n)

}

// fungsi untuk mengkonversi hari ke dalam bentuk angka (hari-ke)
func konversi_hari(data *[100]mahasiswa, n int) {
	var i int

	for i = 0; i < n; i++ {
		switch data[i].hari {
		case "Senin", "senin":
			data[i].hari_ke = 1
		case "Selasa", "selasa":
			data[i].hari_ke = 2
		case "Rabu", "rabu":
			data[i].hari_ke = 3
		case "Kamis", "kamis":
			data[i].hari_ke = 4
		case "Jumat", "jumat":
			data[i].hari_ke = 5
		case "Sabtu", "sabtu":
			data[i].hari_ke = 6
		}
	}
}

// fungsi untuk mengecek apakah jadwal bentrok dengan jadwal sebelumnya
func cek_bentrok(data [100]mahasiswa, n int, i int) bool {
	var j, mulaiA, akhirA, mulaiB, akhirB int
	var bentrok bool

	mulaiA = data[i].jmulai*60 + data[i].mmulai
	akhirA = data[i].jakhir*60 + data[i].makhir
	for j = 0; j < n; j++ {
		bentrok = false
		mulaiB = data[j].jmulai*60 + data[j].mmulai
		akhirB = data[j].jakhir*60 + data[j].makhir
		if data[i].hari_ke == data[j].hari_ke && data[i].nim == data[j].nim && ((mulaiA >= mulaiB && mulaiA < akhirB) || (akhirA > mulaiB && akhirA <= akhirB) || (mulaiA <= mulaiB && akhirA >= akhirB)) && (i != j) {
			fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] JADWAL BENTROK DENGAN DATA SEBELUMNYA! [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\nApakah ingin input ulang?\n╔════════════════════════════════════════╗\n│ %-3s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Input ulang jadwal baru", "ANY", "Kembali ke menu utama")
			bentrok = true
			return bentrok
		}
	}
	return bentrok

}

// fungsi untuk memverifikasi nim mahasiswa
func verif_nim(data [100]mahasiswa, n int, temp *string) bool {
	var ketemu bool = false
	var i int
	var respon string

	fmt.Print("\nSilahkan masukan NIM Mahasiswa : ")
	fmt.Scan(&(*temp))
	// Cari nim apakah cocok (sequntial search)
	for !ketemu && i < n {
		if *temp == data[i].nim {
			ketemu = true
		}
		i++
	}
	if !ketemu {
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] NIM TIDAK DITEMUKAN! [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\nApakah ingin mencoba lagi?\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Ya", "ANY", "Tidak, Kembali ke Opsi Utama")
		fmt.Scan(&respon)
		if respon == "1" {
			return verif_nim(data, n, &(*temp))
		} else {
			return ketemu
		}
	}
	return ketemu
}

// fungsi untuk mengurutkan jadwal berdasarkan hari dan jam
func urutkan_jadwal(arr *[100]mahasiswa, idx int) {
	var i, j, mini, imini int
	// selection sorting hari
	for i = 0; i < idx; i++ {
		mini = arr[i].hari_ke
		imini = i
		for j = i; j < idx; j++ {
			if mini > arr[j].hari_ke {
				mini = arr[j].hari_ke
				imini = j
			}
		}
		if arr[i].hari_ke > mini {
			arr[i], arr[imini] = arr[imini], arr[i]
		}
	}
	// inserion sorting jam
	for i = 1; i < idx; i++ {
		for j = i; j > 0; j-- {
			if (arr[j].hari_ke == arr[j-1].hari_ke) && (arr[j].jmulai*60+arr[j].mmulai < arr[j-1].jmulai*60+arr[j-1].mmulai) {
				arr[j], arr[j-1] = arr[j-1], arr[j]
			}
		}
	}
}

// fungsi untuk menampilkan opsi utama
func opsi_utama(data [100]mahasiswa, n int) {
	var respon, nim string

	konversi_hari(&data, n)

	fmt.Printf("╔══════════════════════════════════════════════════════════════════════╗\n│                   PILIH OPSI YANG INGIN DILAKUKAN                    │\n╠═════╦════════════════════════════════════════════════════════════════╣\n│  %-2s │ %-62s │\n├─────┼────────────────────────────────────────────────────────────────┤\n│  %-2s │ %-62s │\n├─────┼────────────────────────────────────────────────────────────────┤\n│  %-2s │ %-62s │\n├─────┼────────────────────────────────────────────────────────────────┤\n│  %-2s │ %-62s │\n├─────┼────────────────────────────────────────────────────────────────┤\n│  %-2s │ %-62s │\n├─────┼────────────────────────────────────────────────────────────────┤\n│  %-2s │ %-62s │\n├─────┼────────────────────────────────────────────────────────────────┤\n│  %-2s │ %-62s │\n╚═════╩════════════════════════════════════════════════════════════════╝\nINPUT OPSI : ", "1", "Temukan Jadwal", "2", "Tampilkan Jadwal Mahasiswa", "3", "Tambah Jadwal", "4", "Ubah Jadwal", "5", "Hapus Jadwal", "6", "Info Tambahan", "7", "Selesai")

	fmt.Scan(&respon)
	fmt.Printf("\n")

	switch respon {
	case "1":
		opsi_cabang(data, n)
	case "2":
		jadwal_mahasiswa(data, n)
	case "3":
		input_data(&data, &n)
	case "4":
		if verif_nim(data, n, &nim) {
			ubah_jadwal(&data, n, nim)
		} else {
			fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] NIM TIDAK DITEMUKAN, KEMBALI KE MENU UTAMA [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\n")
			opsi_utama(data, n)
		}
	case "5":
		if verif_nim(data, n, &nim) {
			hapus_jadwal(&data, &n, nim)
		} else {
			fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] NIM TIDAK DITEMUKAN, KEMBALI KE MENU UTAMA [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\n")
			opsi_utama(data, n)
		}

	case "6":
		if verif_nim(data, n, &nim) {
			info_tambahan(data, n, &nim)
		} else {
			fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] NIM TIDAK DITEMUKAN, KEMBALI KE MENU UTAMA [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\n")
			opsi_utama(data, n)
		}
	case "7":
		fmt.Printf("\n╔══════════════════════════════════════════════════════════════════════╗\n║ <<<<<<<<<<<<<<<<<  PROGRAM BERAKHIR. TERIMA KASIH  >>>>>>>>>>>>>>>>> ║\n╚══════════════════════════════════════════════════════════════════════╝\n")
	default:
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] RESPONN TIDAK VALID [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\nIngin mencoba lagi?\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Ya", "ANY", "Tidak, keluar dari program")
		fmt.Scan(&respon)
		if respon == "1" {
			opsi_utama(data, n)
		} else {
			fmt.Printf("\n╔══════════════════════════════════════════════════════════════════════╗\n║ <<<<<<<<<<<<<<<<<  PROGRAM BERAKHIR. TERIMA KASIH  >>>>>>>>>>>>>>>>> ║\n╚══════════════════════════════════════════════════════════════════════╝\n")
		}
	}

}

// fungsi untuk menampilkan opsi cabangy
func opsi_cabang(data [100]mahasiswa, n int) {
	var respon, temp string

	fmt.Printf("╔══════════════════════════════════════════════════════════════════════╗\n│                       TEMUKAN BERDASARKAN ...                        │\n╠═════╦════════════════════════════════════════════════════════════════╣\n│  %-2s │ %-62s │\n├─────┼────────────────────────────────────────────────────────────────┤\n│  %-2s │ %-62s │\n├─────┼────────────────────────────────────────────────────────────────┤\n│  %-2s │ %-62s │\n├─────┼────────────────────────────────────────────────────────────────┤\n│  %-2s │ %-62s │\n╚═════╩════════════════════════════════════════════════════════════════╝\nINPUT OPSI : ", "1", "Hari", "2", "Matkul", "3", "Dosen", "4", "Lokasi")

	fmt.Scan(&respon)
	if respon == "1" {
		fmt.Print("\nSILAHLAN MASUKAN HARI : ")
		fmt.Scan(&temp)
		temukan_jadwal(data, n, "hari", temp)
	} else if respon == "2" {
		fmt.Print("\nSILAHKAN MASUKAN MATKUL : ")
		fmt.Scan(&temp)
		temukan_jadwal(data, n, "matkul", temp)
	} else if respon == "3" {
		fmt.Print("\nSIILAHKAN MASUKAN NAMA DOSEN : ")
		fmt.Scan(&temp)
		temukan_jadwal(data, n, "dosen", temp)
	} else if respon == "4" {
		fmt.Print("\nSILAHKAN MASUKAN LOKASI : ")
		fmt.Scan(&temp)
		temukan_jadwal(data, n, "lokasi", temp)
	} else {
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] RESPON TIDAK VALID [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\nIngin mencoba lagi?\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Ya", "ANY", "Tidak, kembali ke Opsi Utama")
		fmt.Scan(&respon)
		if respon == "1" {
			opsi_cabang(data, n)
		} else {
			opsi_utama(data, n)
		}
	}

}

// fungsi untuk menampilkan jadwal berdasarkan keyword
func temukan_jadwal(data [100]mahasiswa, n int, keyword, tujuan string) {
	var arr, unik [100]mahasiswa
	var i, j, idx, count int
	var respon string
	var double bool

	// Salin isi array utama ke array sementara berdasarkan keyword
	if keyword == "hari" {
		for i = 0; i < n; i++ {
			if tujuan == data[i].hari {
				arr[idx] = data[i]
				idx++
			}
		}
	} else if keyword == "matkul" {
		for i = 0; i < n; i++ {
			if tujuan == data[i].matkul {
				arr[idx] = data[i]
				idx++
			}
		}
	} else if keyword == "dosen" {
		for i = 0; i < n; i++ {
			if tujuan == data[i].dosen {
				arr[idx] = data[i]
				idx++
			}
		}
	} else if keyword == "lokasi" {
		for i = 0; i < n; i++ {
			if tujuan == data[i].lokasi {
				arr[idx] = data[i]
				idx++
			}
		}
	}

	if idx == 0 {
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] KEYWORD TIDAK DITEMUKAN! [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\nIngin mencoba keyword lain?\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Cari Keyword lain", "2", "Cari berdasarkan hal lain", "ANY", "Tidak")
		fmt.Scan(&respon)
		if respon == "1" {
			fmt.Print("\nMasukan Keyword baru : ")
			fmt.Scan(&tujuan)
			temukan_jadwal(data, n, keyword, tujuan)
		} else if respon == "2" {
			opsi_cabang(data, n)
		} else {
			opsi_utama(data, n)
		}
	} else {

		//urutkan array sementara
		urutkan_jadwal(&arr, idx)
		//Cetak jadwal berdasarkan keyword
		for i = 0; i < idx; i++ {
			double = false
			for j = 0; j < count; j++ {
				if arr[i].sks == unik[j].sks && arr[i].hari == unik[j].hari && arr[i].lokasi == unik[j].lokasi && arr[i].jmulai == unik[j].jmulai && arr[i].mmulai == unik[j].mmulai && arr[i].dosen == unik[j].dosen && arr[i].matkul == unik[j].matkul {
					double = true
				}
			}
			if !double {
				unik[count] = arr[i]
				count++
			}
		}
		fmt.Printf("╔══════════════════════════════════════════════════════════════════════╗\n")
		for i = 0; i < count; i++ {
			fmt.Printf("║ %-14s │ %d │ %-7s │ %-10s │ %02d:%02d-%02d:%02d │ %-11s║\n", unik[i].matkul, unik[i].sks, unik[i].hari, unik[i].lokasi, unik[i].jmulai, unik[i].mmulai, unik[i].jakhir, unik[i].makhir, unik[i].dosen)
		}
		fmt.Printf("╚══════════════════════════════════════════════════════════════════════╝\n")
		//Opsi lanjutan
		fmt.Printf("\nSILAHKAN PILIH OPSI LANJUTAN\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Tampilkan Jadwal Lain", "ANY", "Kembali ke Menu Utama")
		fmt.Scan(&respon)
		if respon == "1" {
			opsi_cabang(data, n)
		} else {
			opsi_utama(data, n)
		}
	}
}

// fungsi untuk menampilkan jadwal mahasiswa pribadi
func jadwal_mahasiswa(data [100]mahasiswa, n int) {
	var arr [100]mahasiswa
	var respon, temp string
	var i, idx int = 0, 0
	var idxhari, harilama int

	// Cari nim apakah cocok (sequntial search)

	if verif_nim(data, n, &temp) {
		// salin data utama ke array sementara
		for i = 0; i < n; i++ {
			if temp == data[i].nim {
				arr[idx] = data[i]
				idx++
			}
		}
		// urutkan array sementara
		urutkan_jadwal(&arr, idx)
		// Cetak jadwal mahasiswa
		fmt.Printf("\n╔══════════════════════════════════════════════════════════════════════╗\n")
		fmt.Printf("║ NAMA : %-25s │ NIM : %-27s ║\n", arr[0].nama, arr[0].nim)
		for i = 0; i < idx; i++ {
			// Cetak hari
			if arr[i].hari_ke != harilama {
				idxhari = i
				fmt.Printf("╠══════════════════════════════════════════════════════════════════════╣\n║░ ░ ░ ░ ░ ░ ░ ░ ░ ░ ░ ░ ░ ░ ░   %-6s   ░ ░ ░ ░ ░ ░ ░ ░ ░ ░ ░ ░ ░ ░ ░║\n╠══════════════════════════════════════════════════════════════════════╣\n", arr[idxhari].hari)
				harilama = arr[i].hari_ke
			}
			// cetak jadwal per hari
			fmt.Printf("║ %-17s │ %d │ %-10s │ %02d:%02d - %02d:%02d │ %-15s ║\n", arr[i].matkul, arr[i].sks, arr[i].lokasi, arr[i].jmulai, arr[i].mmulai, arr[i].jakhir, arr[i].makhir, arr[i].dosen)
		}
		fmt.Printf("╚══════════════════════════════════════════════════════════════════════╝\n")
		//Opsi lanjutan
		fmt.Printf("\nSilahkan Pilih Opsi Lanjutan\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Tampilkan Jadwal Lain", "ANY", "Kembali ke Menu Utama")
		fmt.Scan(&respon)
		if respon == "1" {
			jadwal_mahasiswa(data, n)
		} else {
			opsi_utama(data, n)
		}
	} else {
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛ ] NIM TIDAK DITEMUKAN, KEMBALI KE MENU UTAMA [ ⁛⁛⁛⁛⁛⁛⁛ ║\n\n")
		opsi_utama(data, n)
	}
}

// fungsi untuk mengubah jadwal
func ubah_jadwal(data *[100]mahasiswa, n int, temp string) {
	var arr [100]mahasiswa
	var field, baru, reinput, respon string
	var i, j, idx, count int
	var ketemu, valid bool

	valid = false
	reinput = "1"
	urutkan_jadwal(&(*data), n)
	arr = *data
	// tampilkan jadwal milik nim tersebut
	fmt.Printf("\nJadwal milik %s :\n", temp)
	fmt.Println("------------------------------------------------------------")
	j = 0
	for i = 0; i < n; i++ {
		if data[i].nim == temp {
			fmt.Printf("%d - %-12s | %-8s | %02d:%02d - %02d:%02d | %-10s | %s\n",
				j+1, data[i].matkul, data[i].hari,
				data[i].jmulai, data[i].mmulai,
				data[i].jakhir, data[i].makhir,
				data[i].lokasi, data[i].dosen)
			j++
		}
	}

	if j == 0 {
		fmt.Println("\nTidak ada jadwal untuk NIM ini.")
		return
	}

	// pilih matkul mana yang mau diubah
	fmt.Print("\nMasukan nama Matkul yang ingin diubah : ")
	fmt.Scan(&idx)

	count = 0
	i = 0
	for i < n && field == "" {
		if arr[i].nim == temp {
			if count == idx-1 {
				field = arr[i].matkul
			}
			count++
		}
		i++
	}
	fmt.Println(field)
	// cari data yang cocok lalu ubah field-nya
	ketemu = false
	for i = 0; i < n; i++ {
		if arr[i].nim == temp && arr[i].matkul == field {
			ketemu = true

			fmt.Printf("\nField yang bisa diubah :\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│  %-2s │ %-32s │\n│  %-2s │ %-32s │\n│  %-2s │ %-32s │\n╚═════╩══════════════════════════════════╝\nPilih field yang ingin diubah : ", "1", "Hari", "2", "Dosen", "3", "Lokasi", "4", "Jam Mulai")
			fmt.Scan(&baru)

			switch baru {
			case "1":
				fmt.Print("Masukan Hari baru : ")
				fmt.Scan(&arr[i].hari)
				switch arr[i].hari {
				case "Senin", "senin":
					arr[i].hari_ke = 1
				case "Selasa", "selasa":
					arr[i].hari_ke = 2
				case "Rabu", "rabu":
					arr[i].hari_ke = 3
				case "Kamis", "kamis":
					arr[i].hari_ke = 4
				case "Jumat", "jumat":
					arr[i].hari_ke = 5
				case "Sabtu", "sabtu":
					arr[i].hari_ke = 6
				}

				if cek_bentrok(arr, n, i) {
					fmt.Scan(&reinput)
					for reinput == "1" {
						fmt.Scan(&arr[i].hari)
						konversi_hari(&arr, n)
						if !cek_bentrok(arr, n, i) {
							reinput = "0"
							valid = true
						} else {
							fmt.Scan(&reinput)
						}

					}
				} else {
					valid = true
				}

			case "2":
				fmt.Print("Masukan Dosen baru : ")
				fmt.Scan(&arr[i].dosen)
			case "3":
				fmt.Print("Masukan Lokasi baru : ")
				fmt.Scan(&arr[i].lokasi)
			case "4":
				fmt.Print("Masukan Jam Mulai baru : ")
				fmt.Scan(&arr[i].jmulai)
				fmt.Print("Masukan Menit Mulai baru : ")
				fmt.Scan(&arr[i].mmulai)
				arr[i].jakhir = (arr[i].jmulai*60 + arr[i].mmulai + arr[i].sks*60) / 60
				arr[i].makhir = (arr[i].jmulai*60 + arr[i].mmulai + arr[i].sks*60) % 60
				if cek_bentrok(arr, n, i) {
					fmt.Scan(&reinput)
					for reinput == "1" {
						fmt.Scan(&arr[i].jmulai, &arr[i].mmulai)
						arr[i].jakhir = (arr[i].jmulai*60 + arr[i].mmulai + arr[i].sks*60) / 60
						arr[i].makhir = (arr[i].jmulai*60 + arr[i].mmulai + arr[i].sks*60) % 60
						if !cek_bentrok(arr, n, i) {
							reinput = "0"
							valid = true
						} else {
							fmt.Scan(&reinput)
						}

					}
				} else {
					valid = true
				}
			}
		}
	}
	if !ketemu {
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] MATKUL TIDAK DITEMUKAN UNTUK NIM TERSEBUT [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\nIngin mencoba lagi?\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Ya", "ANY", "Tidak, kembali ke Opsi Utama")
		fmt.Scan(&respon)
		if respon == "1" {
			ubah_jadwal(&*data, n, temp)
		} else {
			opsi_utama(*data, n)
		}
	}
	if valid {
		*data = arr
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] JADWAL BERHASIL DIUBAH! [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\n")
		opsi_utama(*data, n)
	}

}

// fungsi untuk menampilkan info tambahan
func info_tambahan(data [100]mahasiswa, n int, nim *string) {
	var respon string
	var i, temp int
	// opsi info tambahan
	fmt.Printf("\nInfo Apa Yang Ingin Dilihat\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│  %-2s │ %-32s │\n│  %-2s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Total SKS", "2", "Total Jam", "3", "Sisa Jadwal per Hari")
	fmt.Scan(&respon)
	temp = 0
	if respon == "1" {
		for i = 0; i < n; i++ {
			if data[i].nim == *nim {
				temp += data[i].sks
			}

		}
		fmt.Printf("\nTotal SKS Mahasiswa yang tercatat dalam satu Semester : %d SKS\n", temp)

		fmt.Printf("\nSilahkan Pilih Opsi Lanjutan\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Lihat Info Lain", "ANY", "Kembali ke Menu Utama")
		fmt.Scan(&respon)
		if respon == "1" {
			info_tambahan(data, n, &*nim)
		} else {
			opsi_utama(data, n)
		}

	} else if respon == "2" {
		for i = 0; i < n; i++ {
			if data[i].nim == *nim {
				temp += data[i].sks
			}

		}
		fmt.Printf("\nTotal Jam kuliah Mahasiswa per minggu : %d Jam\n", temp)

		fmt.Printf("\nSilahkan Pilih Opsi Lanjutan\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Lihat Info Lain", "ANY", "Kembali ke Menu Utama")
		fmt.Scan(&respon)
		if respon == "1" {
			info_tambahan(data, n, &*nim)
		} else {
			opsi_utama(data, n)
		}

	} else if respon == "3" {
		sisa_matkul(data, n, *nim)
	} else {
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] RESPON TIDAK VALID [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\nIngin mencoba lagi?\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Ya", "ANY", "Tidak, kembali ke Opsi Utama")
		fmt.Scan(&respon)
		if respon == "1" {
			info_tambahan(data, n, &(*nim))
		} else {
			opsi_utama(data, n)
		}
	}
}

// fungsi untuk menghapus jadwal
func hapus_jadwal(data *[100]mahasiswa, n *int, temp string) {
	var field, konfirmasi, respon string
	var i, j, idx, count int
	var ketemu bool

	urutkan_jadwal(&*data, *n)
	// tampilkan jadwal milik nim tersebut
	fmt.Printf("\nJadwal milik %s :\n", temp)
	fmt.Println("------------------------------------------------------------")
	j = 0
	for i = 0; i < *n; i++ {
		if data[i].nim == temp {
			fmt.Printf("%d - %-12s | %-8s | %02d:%02d - %02d:%02d | %-10s | %s\n",
				j+1, data[i].matkul, data[i].hari,
				data[i].jmulai, data[i].mmulai,
				data[i].jakhir, data[i].makhir,
				data[i].lokasi, data[i].dosen)
			j++
		}
	}

	if j == 0 {
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] TIDAK ADA JADWAL UNTUK NIM INI. [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\n")
	}

	// pilih matkul yang mau dihapus
	fmt.Print("\nMasukan nama Matkul yang ingin dihapus : ")

	fmt.Scan(&idx)

	count = 0
	i = 0
	for i < *n && field == "" {
		if data[i].nim == temp {
			if count == idx-1 {
				field = data[i].matkul
			}
			count++
		}
		i++
	}

	konfirmasi = "-1"
	// konfirmasi sebelum hapus
	if field != "" {
		fmt.Printf("\nYakin ingin menghapus jadwal '%s' milik %s?\n", field, temp)
		fmt.Printf("╔════════════════════════════════════════╗\n│ %-3s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Hapus jadwal tersebut", "ANY", "Batalkan penghapusan")
		fmt.Scan(&konfirmasi)
	}

	if konfirmasi != "1" && konfirmasi != "-1" {
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] PENGHAPUSAN DIBATALKAN [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\n")
	}

	// cari index lalu hapus dengan geser elemen ke kiri
	ketemu = false
	i = 0
	for i < *n && konfirmasi == "1" {
		if data[i].nim == temp && data[i].matkul == field {
			ketemu = true
			for j = i; j < *n-1; j++ {
				data[j] = data[j+1]
			}
			data[*n-1] = mahasiswa{} // kosongkan slot terakhir
			(*n)--
			fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛ ] JADWAL BERHASIL DIHAPUS! KEMBALI KE OPSI UTAMA [ ⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\n")
			i = *n
		}
		i++
	}

	if !ketemu && konfirmasi == "-1" {
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] MATKUL TIDAK DITEMUKAN UNTUK NIM TERSEBUT. [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\nApakah ingin mencoba lagi?\n╔════════════════════════════════════════╗\n│  %-2s │ %-32s │\n│ %-3s │ %-32s │\n╚═════╩══════════════════════════════════╝\nINPUT OPSI : ", "1", "Ya", "ANY", "Tidak , kembali ke Opsi utama")
		fmt.Scan(&respon)
		if respon == "1" {
			hapus_jadwal(&*data, &*n, temp)
		} else {
			opsi_utama(*data, *n)
		}
	} else {
		opsi_utama(*data, *n)
	}

}

func sisa_matkul(data [100]mahasiswa, n int, nim string) {
	var respon, hari string
	var i, jam, menit, count int

	fmt.Printf("\nSILAHKAN MASUKAN HARI SEKARANG : ")
	fmt.Scan(&hari)
	fmt.Printf("SILAHKAN MASUKAN JAM DAN MENIT SEKARANG : ")
	fmt.Scan(&jam, &menit)
	urutkan_jadwal(&data, n)
	for i = 0; i < n; i++ {
		if data[i].nim == nim && data[i].hari == hari {
			if jam*60+menit < data[i].jmulai*60+data[i].mmulai {
				count++
			} else if (jam*60+menit > data[i].jmulai*60+data[i].mmulai) && (jam*60+menit < data[i].jakhir*60+data[i].makhir) {
				fmt.Printf("PERTEMUAN YANG SEDANG BERLANGSUNG :\n%-10s ║ %d ║ %-10s ║ %02d:%02d - %02d:%02d ║ %-15s\n", data[i].matkul, data[i].sks, data[i].lokasi, data[i].jmulai, data[i].mmulai, data[i].jakhir, data[i].makhir, data[i].dosen)
			}
		}
	}
	if count <= 0 {
		fmt.Printf("\n║ ⁛⁛ ] TIDAK ADA PERTEMUAN TERSISA HARI INI, SELAMAT BERISTIRAHAT [ ⁛⁛ ║\n\n")
	} else {
		fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] TERSISA %-2d PERTEMUAN LAGI HARI INI [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\n", count)
	}
	fmt.Printf("INPUT TOMBOL APAPUN UNTUK LANJUT\n")
	fmt.Scan(&respon)
	fmt.Printf("\n║ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ] KEMBALI KE MENU UTAMA... [ ⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛⁛ ║\n\n")

	opsi_utama(data, n)
}

func main() {
	var data [100]mahasiswa
	var n int

	data_default(&data, &n)

	fmt.Printf("\n╔══════════════════════════════════════════════════════════════════════╗\n║ <<<<<  SELAMAT DATANG DI JADWALKU - MANAJEMEN JADWAL MAHASISWA >>>>> ║\n╚══════════════════════════════════════════════════════════════════════╝\n\n")
	opsi_utama(data, n)
}
