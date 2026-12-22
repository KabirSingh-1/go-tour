package main

import "fmt"

var c, python, java bool

func main() {
	var i int
	fmt.Println(i, c, python, java)
}
// Line-by-line breakdown
// var: Keyword used to declare variables.

// c, python, java: Comma-separated list of variable names.

// bool: Type placed at the end (just like Go function parameters).

// Package scope: Because this line sits outside func main() (line 5), all three variables are available anywhere in package main.


// i → 0 (zero value for int)

// c → false (zero value for bool)

// python → false (zero value for bool)

// java → false (zero value for bool)