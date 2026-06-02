package main

import (
	"fmt"
	"math"
)

func main() {
	// Nếu Pi được viết là pi thì nó không thể được nhìn thấy trong package main này và
	// sẽ ném ra lỗi undifined : math.pi
	fmt.Println(math.Pi)
}
