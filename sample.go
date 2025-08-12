package main

import "fmt"

func main() {
	latfungsistring()
	array()
}

func bolean() {
	fmt.Println("ini adalah bolean false", false)
	fmt.Println("ini adalah bolean true", true)
}

func latfungsistring() {
	var nama string
	nama = "Yasir Khoirul Huda"
	var name1 = "huda"
	fmt.Println(nama)
	fmt.Println(name1)
	fmt.Println("nama saya yang terkahir", name1)
	fmt.Println("ini adalah panjang nama = ", len(nama))
	fmt.Println("ini adalah huruf pertama = ", nama[0]) //ini akan menghasilkan byte

}

func shorthandtipedata() {
	nama := "yasir khoirul huda"
	fmt.Println(nama)
	nama = "bambang pamungkas"
	fmt.Println(nama)
	const (
		namapertama = "yasir"
		namaterakht = "huda"
	)
	fmt.Println(namapertama)
}
func konversi() {
	var angka = 32
	var flooat = float32(angka)
	var nama = "Yasir Khoirul Huda"
	var kehururf = string(nama[0])
	fmt.Println(flooat)
	fmt.Println(kehururf)
}

func array() {
	var namaarray [3]string
	namaarray[0] = "yasir"
	namaarray[1] = "huda"
	fmt.Println(namaarray[1])

	var anilai = [3]int{
		90, 80, 20,
	}

	//coba membuat slice
	nama := [...]string{"yasir", "budi", "ahmad", "yanto", "agus"}
	slice := nama[2:5]
	//slice itu mirip pointer dia akan menunjuk data array
	fmt.Println(slice)
	fmt.Println(anilai)

	slice2 := nama[:]
	hasilslice2 := append(slice2, "siti", "aji")
	fmt.Println(hasilslice2)
	fmt.Println("panjang dari slice", len(hasilslice2))
	fmt.Println("kapasitas dari slice", cap(hasilslice2))

	//membuat slice dengan range nilai
	slicerange := make([]string, 0, 20)
	fmt.Println("ini adalah kapasitas slice range", cap(slicerange))
}
