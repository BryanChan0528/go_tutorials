package main

import (
	// "errors"
	"fmt"
)

func main() {
	// var printValue string = "Hello World"
	// printMe(printValue)

	// var intNum1 int = 11
	// var intNum2 int = 2
	// var result, remainder, err = intDivision(intNum1, intNum2)
	// if err != nil {
	// 	fmt.Println(err.Error())
	// 	return
	// } else if remainder == 0 {
	// 	fmt.Printf("result: %d\n", result)
	// } else {
	// 	fmt.Printf("result: %d, remainder: %d\n", result, remainder)
	// }
	intArr := [...]int32{1, 2, 3}
	fmt.Println(intArr)

	var intSlice []int32 = []int32{4, 5, 6}
	fmt.Println(intSlice)

	fmt.Printf("intSlice len: %d, cap: %d\n", len(intSlice), cap(intSlice))
	intSlice = append(intSlice, 7)
	fmt.Println(intSlice)

	fmt.Printf("intSlice len: %d, cap: %d\n", len(intSlice), cap(intSlice))

	var intSlice2 []int32 = []int32{8, 9}
	intSlice = append(intSlice, intSlice2...)
	fmt.Println(intSlice)

	fmt.Printf("intSlice len: %d, cap: %d\n", len(intSlice), cap(intSlice))

	var intSlice3 []int32 = make([]int32, 3, 8)
	fmt.Println(intSlice3)

	var myMap map[string]uint8 = make(map[string]uint8)
	fmt.Println(myMap)

	var myMap2 = map[string]uint8{"Adam": 23, "Sarah": 45}
	fmt.Println(myMap2["Adam"])
	var age, ok = myMap2["Adam"]
	// delete(myMap2, "Adam")
	if ok {
		fmt.Printf("Adam's age is %d\n", age)
	} else {
		fmt.Println("Adam's age is not found")
	}

	for name := range myMap2 {
		fmt.Printf("%s's age is %d\n", name, myMap2[name])
	}

	for i, v := range intArr {
		fmt.Printf("intArr[%d] = %d\n", i, v)
	}
}

// func printMe(printValue string) {
// 	fmt.Println(printValue)
// }

// func intDivision(numerator int, denominator int) (int, int, error) {
// 	var err error
// 	if denominator == 0 {
// 		err = errors.New("Cannot divide by zero")
// 		return 0, 0, err
// 	}
// 	var result int = numerator / denominator
// 	var remainder int = numerator % denominator
// 	return result, remainder, err
// }
