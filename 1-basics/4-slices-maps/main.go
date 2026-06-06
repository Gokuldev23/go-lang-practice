package main

import "fmt"

func main() {

	slice := []string{"a", "b"}
	slice = append(slice, "c")
	length := len(slice)
	fmt.Printf("works %v,%d\n", slice, length)

	for i, v := range slice {
		fmt.Printf("%d,%s\n", i, v)
	}

	for _, v := range slice {
		fmt.Printf("%s\n", v)
	}

	m:=map[string]int{"one":1,"two":2}
	m["three"] = 3
	delete(m,"two")
	v, ok := m["three"]
	fmt.Printf("%v,%d,%t\n",m,v,ok)
}
