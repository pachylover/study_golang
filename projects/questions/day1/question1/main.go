package main

import (
	"fmt"
	"math"
)

func main() {
	// const로 원주율 Pi를 선언하고,
	// var로 반지름 r을 입력받아
	// 원의 넓이를 계산하는 프로그램을 작성하세요.
	const Pi = math.Pi
	var radius float64

	fmt.Println("반지름을 입력하세요.")

	fmt.Scanln(&radius)

	fmt.Println(
		"반지름 : ",
		radius,
		" 넓이 : ",
		Pi*radius*radius,
	)
}
