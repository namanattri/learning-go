package main

import "fmt"

var version = "1.0.0"

func main() {
	var name string
	name = "Naman"

	fmt.Println(name)

	var age int = 30

	fmt.Println(age)

	var country = "India"
	fmt.Println(country)

	city := "Delhi"
	fmt.Println(city)

	var x, y, z int = 1, 2, 3
	fmt.Println(x, y, z)

	a, b, c := "Go", 42, true
	fmt.Println(a, b, c)

	var nm int
	var st string
	var bl bool
	fmt.Println(nm, st, bl)

	fmt.Println(version)
}
