package learning

import (
	"fmt"
)

func LoopingGo() {

	// basic looping
	// for i := 0; i < 10; i++ {
	// 	fmt.Println("mencetak angka: ", i)
	// }

	// inisialisasi looping seperti while pada bahasa pemrograman lain
	// i := 0
	// for i < 10 {
	// 	fmt.Println("mencetak angka: ", i)
	// 	i++
	// }

	// looping dengan slice atau array
	// penggunaan slice pada for bernilai 2 yaitu key dan value
	buah := []string{"anggur", "jeruk", "apel"}
	// for index, namaBuah := range buah {
	// 	fmt.Println("index ke: ", index, "name buah: ", namaBuah)
	// }

	// looping dengan slice tapi tidak ingin mendeklarasikan variabel (tidak ingin mengambil index)
	for _, nameBuah := range buah {
		fmt.Println("name buah: ", nameBuah)
	}
}
