package main

import "fmt"

func main() {
	fmt.Println("Hello from a tiny Go CLI prototype.")
	var user_input string
	fmt.Scanln(&user_input)
	fmt.Println(user_input)
}
