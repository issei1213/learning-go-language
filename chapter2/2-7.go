// You can edit this code!
// Click here and start typing.
package main

import "fmt"

func main() {
	// 1
	var i int = 20
	var f float64 = float64(i)
	fmt.Println(i, f)

	// 2

	// 3
	var b byte = 255 + 1
	var smallI int32 = 4294967295 + 1
	var bigI uint64 = 18446744073709551615 + 1

	fmt.Println(b, smallI, bigI)
}
