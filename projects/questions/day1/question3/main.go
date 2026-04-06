package main

import "fmt"

func main() {
	// 점수 score를 입력받아 다음과 같이 출력하는 프로그램을 작성하세요.
	// score >= 90: A
	// score >= 80: B
	// score >= 70: C
	// score < 70: F
	// if 안에서 val := score 형태의 짧은 선언을 사용해보세요.
	var score int

	fmt.Println("점수를 입력하세요.")
	fmt.Scan(&score)

	if val := score; val >= 90 {
		fmt.Println("A")
	} else if val >= 80 {
		fmt.Println("B")
	} else if val >= 70 {
		fmt.Println("C")
	} else {
		fmt.Println("F")
	}
}
