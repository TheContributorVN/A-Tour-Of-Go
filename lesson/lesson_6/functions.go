package main

import (
	"fmt"
)

// Cách đọc của Go là từ trái sang phải
// Hàm add ở đây được hiểu là đang không trả về giá trị
/*
	Cấu trúc một hàm trong Go là
	func <Function Name>("<Arguments>") <Return Type>{

	}
*/
// Version 1
// func add(a int, b int) {
// 	fmt.Println(a + b)
// }

// Version 2
func add(a, b int) {
	fmt.Println(a + b)
}

/*
	Go cho phép các tham số của hàm có cũng kiểu được viết vắng tắt
	Hàm add phía trên có thể được viết thành
	func add(a, b int) {
		fmt.Println(a + b)
	}
*/
/*
	Trong Go cho phép trả về nhiều giá trị
	Cấu trúc hàm trả có nhiều kết quả trả về
	Các giá trị trả về được ngăn cách nhau bởi dấu , tương tự như tham số
	func <Function Name>("<Arguments>") <Multi Return Type>{
		// function body
	}
	Example:
	func GetFirstAndLastName(fullname string) <string, string>{

	}
*/

func main() {
	fmt.Print("Call function Add version 2. \n")
	add(10, 20)
}
