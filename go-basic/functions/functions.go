package main

import "fmt"

func add(x int, y int) int {
	return x + y
}

func subtract(x, y int) int { // functions continued
	return x - y
}

func main() {
	fmt.Println(add(10, 10))
	fmt.Println(subtract(20, 10))
}
