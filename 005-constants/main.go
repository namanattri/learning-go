package main

import (
	"fmt"
)

const version = "1.0.0"

func main() {
	const pi = 3.14159
	fmt.Println(pi)

	// pi = 4.356

	const typedPi float64 = 3.1415
	fmt.Println(typedPi)

	const untypedPi = 3.1415

	var f float64 = untypedPi
	fmt.Println(f)
	// var i int = untypedPi

	printFloat(untypedPi)

	const (
		http  = 80
		https = 443
	)
	fmt.Println("http: ", http, "https: ", https)
	const (
		port     = 8080
		hostname = "abc.xyz"
		timeout  = 10.5
	)
	fmt.Println(hostname, port, timeout)
	const timeoutS = 10
	const timeoutMS = timeoutS * 1000
	fmt.Println("Timeout in ms: ", timeoutMS)

	// const iVal = getInt()

	const (
		A = iota // 0
		B        // 1
		C        // 2
	)
	fmt.Println(A, B, C)
	const (
		StatusPending = iota
		StatusOnHold
		StatusApproved
		StatusRejected
	)
	const (
		RoleGuest = iota + 1
		RoleUser
		RoleAdmin
	)
	fmt.Println(RoleGuest, RoleUser, RoleAdmin)
	fmt.Println(version)
}

func printFloat(x float64) {
	fmt.Println(x)
}

func getInt() int {
	return 5
}
