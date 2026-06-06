package main

import "fmt"

func main() {

	var country string = "India"
	var city = "Chennai"
	pincode := 609503
	var count int = 4
	var float float64
	var active bool
	float = float + float64(count)

	for i := 2; i < 4; i++ {
		fmt.Println(i)
	}

	for pincode < 700231 {
		pincode = pincode + 30000
		fmt.Println(pincode)
	}
	switch city {
	case "Chennai":
		pincode = 500032
	default:
		pincode = 000000
	}

	if count == 0 {
		active = true
	} else {
		active = false
	}

	fmt.Printf("%s,%s,%d,%d,%f,%t\n", country, city, pincode, count, float, active)
}
