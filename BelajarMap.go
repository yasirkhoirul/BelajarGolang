package main

import "fmt"

func main() {

	fmt.Println("helo")
	nama := "yasir"
	namakakak1 := "daffa"
	namakakak2 := "fahri"
	belajarmap1()
	hasil := fungsiwithreturn(nama)
	fmt.Println(hasil)
	hasilstring1, hasilstring2 := multiplereturn(namakakak1, namakakak2)
	fmt.Println(hasilstring2)
	fmt.Println(hasilstring1)
}

func belajarmap1() {
	//map itu memeliki key dan value dan key nya itu bisa kita gunakan tipe data yang berbeda yang penting unik
	person := map[string]string{
		"m1": "yasir khoirul huda",
		"m2": "setia aji",
	}

	//kondisionalprimitif
	nama := "m2"
	fmt.Println(person[nama])
	if person[nama] == "" {
		fmt.Println("data tidak ditemukan")
	} else {
		fmt.Println("data ditemukan")
	}
	//yang baik
	value, cekvalue := person[nama]
	if cekvalue {
		fmt.Println("kondisiional yang lebih baik", value)
	} else {
		fmt.Println("tidak ada value tersebut", value)
	}
}

func fungsiwithreturn(nama string) string {
	nilai := "nama saya adalah " + nama
	return nilai
}
func multiplereturn(nama string, nama1 string) (string, string) {
	nilai := "nama kakak saya adalah " + nama
	nilai1 := "nama kakak kedua saya adalah " + nama1
	return nilai, nilai1
}
