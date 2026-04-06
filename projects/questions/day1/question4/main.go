package main

import "fmt"

func main() {
	// for 반복문을 사용해 1부터 20까지 숫자 중 짝수만 출력하는 프로그램을 작성하세요.
	num := 20

	for i := 2; i <= num; i = i + 2 {
		fmt.Println(i)
	}

	for i := 1; i < 100; i = i * 2 {
		fmt.Println(i)
	}
}
