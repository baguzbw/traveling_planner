package main

import "fmt"

const NMAX = 100

type Pengeluaran struct {
	id       int
	nama     string
	kategori string
	jumlah   int
}

var data [NMAX]Pengeluaran
var n int

func totalPengeluaran() int {
	total := 0
	for i := 0; i < n; i++ {
		total = total + data[i].jumlah
	}
	return total
}

func nextId() int {
	maxId := 0
	for i := 0; i < n; i++ {
		if data[i].id > maxId {
			maxId = data[i].id
		}
	}
	return maxId + 1
}

func seqSearchId(id int) int {
	i := 0
	ketemu := false
	for i < n && !ketemu {
		ketemu = data[i].id == id
		if !ketemu {
			i++
		}
	}
	if ketemu {
		return i
	}
	return -1
}

func seqSearchKategori(kat string) int {
	i := 0
	ketemu := false
	for i < n && !ketemu {
		ketemu = data[i].kategori == kat
		if !ketemu {
			i++
		}
	}
	if ketemu {
		return i
	}
	return -1
}

func binSearchKategori(kat string) int {
	lo := 0
	hi := n - 1
	mid := 0
	ketemu := false
	for lo <= hi && !ketemu {
		mid = (lo + hi) / 2
		if data[mid].kategori == kat {
			ketemu = true
		} else if data[mid].kategori < kat {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if ketemu {
		return mid
	}
	return -1
}

func kategoriValid(kat string) bool {
	return kat == "transportasi" || kat == "akomodasi" ||
		kat == "makanan" || kat == "hiburan" || kat == "lainnya"
}

func tanyaArah() bool {
	var arah string
	fmt.Print("Urutan (A = Ascending / D = Descending): ")
	fmt.Scan(&arah)
	return arah == "A" || arah == "a"
}

func tampilSatuData(p Pengeluaran) {
	fmt.Printf("  [%d] %-22s %-15s Rp%d\n", p.id, p.nama, p.kategori, p.jumlah)
}

func tampilSemua() {
	fmt.Printf("\n  %-4s %-22s %-15s %s\n", "ID", "Nama", "Kategori", "Jumlah")
	fmt.Println("  ---------------------------------------------------")
	if n == 0 {
		fmt.Println("  (belum ada data)")
	} else {
		for i := 0; i < n; i++ {
			tampilSatuData(data[i])
		}
	}
	fmt.Println("  ---------------------------------------------------")
	fmt.Printf("  Total: Rp%d\n", totalPengeluaran())
}

func inputPengeluaran(p *Pengeluaran) {
	fmt.Print("Nama (tanpa spasi)   : ")
	fmt.Scan(&p.nama)
	fmt.Print("Kategori             : ")
	fmt.Print("(transportasi/akomodasi/makanan/hiburan/lainnya)\n> ")
	fmt.Scan(&p.kategori)
	valid := kategoriValid(p.kategori)
	for !valid {
		fmt.Print("Kategori tidak valid. Masukkan ulang: ")
		fmt.Scan(&p.kategori)
		valid = kategoriValid(p.kategori)
	}
	fmt.Print("Jumlah (Rp)          : ")
	fmt.Scan(&p.jumlah)
}

func tambahData() {
	if n >= NMAX {
		fmt.Println("Data sudah penuh, tidak dapat menambah.")
	} else {
		var p Pengeluaran
		p.id = nextId()
		inputPengeluaran(&p)
		data[n] = p
		n++
		fmt.Printf("Pengeluaran berhasil ditambahkan dengan ID %d.\n", p.id)
	}
}

func ubahData() {
	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		var id int
		fmt.Print("Masukkan ID yang akan diubah: ")
		fmt.Scan(&id)
		idx := seqSearchId(id)
		if idx == -1 {
			fmt.Printf("ID %d tidak ditemukan.\n", id)
		} else {
			fmt.Println("Data saat ini:")
			tampilSatuData(data[idx])
			fmt.Println("Masukkan data pengganti:")
			inputPengeluaran(&data[idx])
			fmt.Println("Data berhasil diubah.")
		}
	}
}

func hapusData() {
	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		var id int
		fmt.Print("Masukkan ID yang akan dihapus: ")
		fmt.Scan(&id)
		idx := seqSearchId(id)
		if idx == -1 {
			fmt.Printf("ID %d tidak ditemukan.\n", id)
		} else {
			for i := idx; i < n-1; i++ {
				data[i] = data[i+1]
			}
			n--
			fmt.Printf("Data dengan ID %d berhasil dihapus.\n", id)
		}
	}
}

func selectionSortJumlah(asc bool) {
	for i := 0; i < n-1; i++ {
		idxTerpilih := i
		for j := i + 1; j < n; j++ {
			var lebihPrioritas bool
			if asc {
				lebihPrioritas = data[j].jumlah < data[idxTerpilih].jumlah
			} else {
				lebihPrioritas = data[j].jumlah > data[idxTerpilih].jumlah
			}
			if lebihPrioritas {
				idxTerpilih = j
			}
		}
		temp := data[i]
		data[i] = data[idxTerpilih]
		data[idxTerpilih] = temp
	}
}

func insertionSortKategori(asc bool) {
	for i := 1; i < n; i++ {
		kunci := data[i]
		j := i - 1
		var harusGeser bool
		if asc {
			harusGeser = j >= 0 && data[j].kategori > kunci.kategori
		} else {
			harusGeser = j >= 0 && data[j].kategori < kunci.kategori
		}
		for harusGeser {
			data[j+1] = data[j]
			j--
			if asc {
				harusGeser = j >= 0 && data[j].kategori > kunci.kategori
			} else {
				harusGeser = j >= 0 && data[j].kategori < kunci.kategori
			}
		}
		data[j+1] = kunci
	}
}

func cariSequential() {
	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		var kat string
		fmt.Print("Masukkan kategori yang dicari: ")
		fmt.Scan(&kat)
		idx := seqSearchKategori(kat)
		if idx == -1 {
			fmt.Printf("Kategori '%s' tidak ditemukan.\n", kat)
		} else {
			fmt.Printf("Hasil Sequential Search untuk kategori '%s':\n", kat)
			for i := 0; i < n; i++ {
				if data[i].kategori == kat {
					tampilSatuData(data[i])
				}
			}
		}
	}
}

func cariBinary() {
	if n == 0 {
		fmt.Println("Data masih kosong.")
	} else {
		fmt.Println("[!] Pastikan data sudah diurutkan berdasarkan kategori A-Z")
		fmt.Println("    (Gunakan menu 7, pilih A = Ascending) sebelum mencari.")
		var kat string
		fmt.Print("Masukkan kategori yang dicari: ")
		fmt.Scan(&kat)
		idx := binSearchKategori(kat)
		if idx == -1 {
			fmt.Printf("Kategori '%s' tidak ditemukan.\n", kat)
		} else {
			fmt.Printf("Hasil Binary Search untuk kategori '%s':\n", kat)
			kiri := idx
			masihKiri := kiri > 0 && data[kiri-1].kategori == kat
			for masihKiri {
				kiri--
				masihKiri = kiri > 0 && data[kiri-1].kategori == kat
			}
			for kiri < n && data[kiri].kategori == kat {
				tampilSatuData(data[kiri])
				kiri++
			}
		}
	}
}

func tampilLaporan(budget int) {
	var katList [5]string
	katList[0] = "transportasi"
	katList[1] = "akomodasi"
	katList[2] = "makanan"
	katList[3] = "hiburan"
	katList[4] = "lainnya"

	total := totalPengeluaran()
	selisih := budget - total

	fmt.Println("\n======= LAPORAN BUDGET TRAVELING =======")
	fmt.Printf("Anggaran direncanakan  : Rp%d\n", budget)
	fmt.Printf("Total pengeluaran      : Rp%d\n", total)
	fmt.Println("-----------------------------------------")
	if selisih >= 0 {
		fmt.Printf("Sisa anggaran          : Rp%d\n", selisih)
		fmt.Println("Status                 : AMAN")
	} else {
		fmt.Printf("Kelebihan pengeluaran  : Rp%d\n", -selisih)
		fmt.Println("Status                 : MELEBIHI ANGGARAN")
		fmt.Println("Saran: Tinjau kembali pengeluaran terbesar.")
		fmt.Println("       Kurangi kategori yang bersifat non-esensial.")
	}
	fmt.Println("-----------------------------------------")
	fmt.Printf("  %-15s %12s   %s\n", "Kategori", "Subtotal", "Item")
	fmt.Println("  -----------------------------------------")
	for k := 0; k < 5; k++ {
		subTotal := 0
		count := 0
		for i := 0; i < n; i++ {
			if data[i].kategori == katList[k] {
				subTotal = subTotal + data[i].jumlah
				count = count + 1
			}
		}
		fmt.Printf("  %-15s Rp%9d   %d item\n", katList[k], subTotal, count)
	}
	fmt.Println("=========================================")
}

func main() {
	var budget int
	var pilihan int
	budget = 0
	selesai := false

	fmt.Println("APLIKASI PENGELOLAAN BUDGET TRAVELING")
	fmt.Println("Topik 20")


	for !selesai {
		fmt.Println("\n---------------- MENU ----------------")
		fmt.Println(" 1. Tambah pengeluaran")
		fmt.Println(" 2. Ubah pengeluaran")
		fmt.Println(" 3. Hapus pengeluaran")
		fmt.Println(" 4. Cari berdasarkan kategori (Sequential Search)")
		fmt.Println(" 5. Cari berdasarkan kategori (Binary Search)")
		fmt.Println(" 6. Urutkan berdasarkan jumlah (Selection Sort)")
		fmt.Println(" 7. Urutkan berdasarkan kategori (Insertion Sort)")
		fmt.Println(" 8. Tampilkan semua data")
		fmt.Println(" 9. Laporan budget")
		fmt.Println("10. Set anggaran perjalanan")
		fmt.Println(" 0. Keluar")
		fmt.Println("--------------------------------------")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)

		if pilihan == 0 {
			selesai = true
		} else if pilihan == 1 {
			tambahData()
		} else if pilihan == 2 {
			ubahData()
		} else if pilihan == 3 {
			hapusData()
		} else if pilihan == 4 {
			cariSequential()
		} else if pilihan == 5 {
			cariBinary()
		} else if pilihan == 6 {
			selectionSortJumlah(tanyaArah())
			tampilSemua()
		} else if pilihan == 7 {
			insertionSortKategori(tanyaArah())
			tampilSemua()
		} else if pilihan == 8 {
			tampilSemua()
		} else if pilihan == 9 {
			tampilLaporan(budget)
		} else if pilihan == 10 {
			fmt.Print("Total anggaran perjalanan (Rp): ")
			fmt.Scan(&budget)
			fmt.Printf("Anggaran ditetapkan: Rp%d\n", budget)
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
	fmt.Println("\nTerima kasih. Program selesai.")
}