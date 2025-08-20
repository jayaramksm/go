package main

import (
	"fmt"
	"strconv"
	"time"
)

var globel = "globel"

func abc() {
	fmt.Println("Hello, Go is working!")
}
func divide(a, b int) (int, int) {
	quotient := a / b
	fmt.Println("quotient==>", a, b, quotient)
	remainder := a % b
	return quotient, remainder
}

func rectangle(width, height int) (area int, perimeter int) {
	area = width * height
	perimeter = 2 * (width + height)
	return // automatically returns area, perimeter
}

type User struct {
	Name string
	Age  int
}

func main() {
	name := "jayaram"
	var name12 = "hello"
	var name1 string = "hello"
	const age int = 26

	q, p := rectangle(4, 5)
	fmt.Println("Area:", q, "Perimeter:", p)

	q, r := divide(10, 3)

	fmt.Println(divide(2, 3))
	abc()
	fmt.Println("Hello, Go is working!", q, r, name, name1, name12, age)

	//Multiple Variables
	var a, b, c int = 1, 2, 3
	d, e := 10, "hello"
	fmt.Println("Multiple Variables==>", a, b, c, d, e)

	// Declare array with size
	var arr [3]int
	arr[0] = 10
	arr[1] = 20
	arr[2] = 30

	// Shorthand initialization
	nums := [3]int{1, 2, 3}
	fmt.Println("array==>", arr, arr[2], nums, nums[2])

	// Slice declaration
	nums1 := []int{10, 20, 30}
	fmt.Println("nums:", nums1)

	// Append elements
	nums1 = append(nums1, 40, 50)
	fmt.Println("after append:", nums1)

	arr1 := []int{1, 2}
	arr1 = append(arr1, 20, 30)
	fmt.Println("sub-slice:", arr1)

	// Slice a slice
	sub := nums1[1:4] // elements at index 1 to 3
	fmt.Println("sub-slice:", sub)

	// LOOPs

	for i := 0; i < 5; i++ {
		fmt.Println("loop: i", i)
	}

	//In Go, there is no while keyword. Instead, use for with only condition.

	j := 0
	for j < 3 {
		fmt.Println("j =", j)
		j++
	}

	//Infinite Loop
	for {
		fmt.Println("This runs forever!")
		break // use break to stop
	}
	// Without break, it loops infinitely.

	//Loop with range (used for arrays, slices, maps, strings)

	maps := []int{10, 20, 30}

	for index, value := range maps {
		fmt.Println("Index:", index, "Value:", value)
	}

	users := map[string]int{"Jaya": 25, "Ram": 30}

	//Example with Map
	for key, value := range users {
		fmt.Println("Name:", key, "Age:", value, globel)
	}

	//Example with String
	for index, char := range "GoLang" {
		fmt.Printf("Index: %d, Char: %c\n", index, char)
	}
	//convert str to num
	str := "99.5"

	num, err := strconv.ParseFloat(str, 64) // string → float64
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Converted float:", num)
	}

	// Get current local time
	now := time.Now()
	fmt.Println("Current Time:", now)

	// Different formats
	fmt.Println("Date:", now.Format("2006-01-02"))
	fmt.Println("Time:", now.Format("15:04:05"))
	fmt.Println("Custom:", now.Format("02-Jan-2006 03:04 PM"))

	fmt.Println("Year:", now.Year())
	fmt.Println("Month:", now.Month())
	fmt.Println("Day:", now.Day())
	fmt.Println("Hour:", now.Hour())
	fmt.Println("Minute:", now.Minute())
	fmt.Println("Second:", now.Second())

	// pointer

	x := 10
	ptr := &x // pointer to x

	*ptr = 20                              // change value at address
	fmt.Println("x after change:", x, ptr) // 20

	//  u := User{"Alice", 25}
	// p := &u   // pointer to struct

	// p.Age = 30   // directly update via pointer
	// fmt.Println(u) // {Alice 30}

}
