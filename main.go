package main

import "fmt"

func main() {
	//1 zadanie
	for i := 1; i <= 20; i++ {
		fmt.Println(i)
	}
	//2 zadanie
	sum := 0

	for i := 1; i <= 100; i++ {
		sum += i
	}

	fmt.Println(sum)
	//3 zadanie
	number := 5

	for i := 1; i <= 10; i++ {
		fmt.Printf("%d * %d = %d\n", number, i, number*i)
	}
	//4 zadanie
	var n int
	fmt.Scan(&n)

	for i := 1; i <= n; i++ {
		if i%3 == 0 {
			fmt.Println(i)
		}
	}
	//5 zadanie
	var number int
	fmt.Scan(&number)

	count := 0

	for number > 0 {
		number = number / 10
		count = count + 1
	}

	fmt.Println(count)
	//6 zadanie
	text := "Developer"

	for i := 0; i < 9; i++ {
		fmt.Printf("%c\n", text[i])
	}
	//7 zadanie
	balance := 3000
	var num int
	for {
		fmt.Scan(&num)

		if num == 1 {
			fmt.Println(balance)
		} else if num == 2 {
			balance = balance + 500
		} else if num == 3 {
			balance = balance - 200
		} else if num == 0 {
			fmt.Println("Выход из программы")
			break
		}
	}

}
