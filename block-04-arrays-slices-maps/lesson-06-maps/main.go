package main

import "fmt"

func main() {
	seats := map[string]map[string]int{"blue": {"premium": 6}}
	fmt.Println(len(seats))
	for k, v := range seats {
		fmt.Printf("Key: [%v] Value: [%v]\n", k, v)
		fmt.Println(v["premium"])
	}
}
