package main

import "fmt"

// defer akan dipanggil ketika sebuah fungsi selesai dijalankan
func logging() {
	fmt.Println("fungsi selesai dijalankan")
}

type Cekword func(string) bool

func lakkukanpengecekan(nama string, cek Cekword) {
	defer logging() //ini adalah contoh pemanggilan defer
	if cek(nama) {
		fmt.Println("kata kotor")
	} else {
		fmt.Println("bukan termasuk kata kotor")
	}
}

func main() {

	isi := func(data string) bool {
		return data == "anjing"
	}

	lakkukanpengecekan("babi", isi)

	//contoh yang langsung dieksekusi
	func(nama string) {
		fmt.Println("nama saya adalah " + nama)
	}("yasir")

}
