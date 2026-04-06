package main

import "fmt"

func main() {
	// int 타입 변수 a와 float64 타입 변수 b를 선언하고,
	// 둘의 합을 float64로 출력하는 코드를 작성하세요.
	var a int
	var b float64

	fmt.Println("정수와 실수를 입력하세요.")
	fmt.Scan(&a, &b)

	fmt.Println("a =", a, "b =", b)
	fmt.Println(float64(a) + b)
}
