package main

import "fmt"

/*
func add(a int, b int) {
	sum := a + b
	fmt.Println("Sum is:", sum)

}
func multiply(a int, b int) int {
	mul := a * b
	return mul

}

func getNumbers(a int, b float32) (float32, float32) {
	sum := float32(a) + b
	mul := float32(a) * b
	return sum, mul
}
*/

func showWelcome() {
	fmt.Println("Welcome to our application")
}

func getName() string {
	var name string

	fmt.Println("Please enter your name: ")
	fmt.Scanln(&name)
	return name
}

func showNames(showName string) {
	fmt.Println("Hello " + showName + "! Welcome to our application.")
}

func getCgpa() float32 {
	var cgpa float32
	fmt.Println("Please enter your cgpa: ")
	fmt.Scanln(&cgpa)
	return cgpa
}

func printCgpa(cgpa float32) {
	fmt.Println("Your cgpa is:", cgpa)
}
func scholarshipEligibility(cgpa float32) {
	if cgpa >= 3.5 {
		fmt.Println("You are eligible for scholarship")
	} else {
		fmt.Println("You are not eligible for scholarship")
	}
}

func add(a int, b int) int {
	sum := a + b
	return sum
}
func getTwoNumbers(a int, b int) int {

	var num1 int
	var num2 int
	fmt.Println("Please enter two numbers to add")
	fmt.Scanln(&num1, &num2)
	sum := num1 + num2
	return sum

}

func main() {
	/*
		age := 18
		var gender string = "Male"
		c := 30.5
		fmt.Println(age)
		fmt.Println(gender)
		fmt.Println(c)

			if age >= 18 && gender == "Male" {
				fmt.Println("You are eligible for marriage")
			} else {
				fmt.Println("You are not eligible for marriage")
			}
	*/
	/* for funtion calls
	a := 10
	b := 20
	add(a, b)
	add(100, 200)
	d := 5
	e := 2
	c := multiply(d, e)
	f, g := getNumbers(5, 2.5)
	fmt.Println("Multiplication is:", c)
	fmt.Println("Sum and Multiplication are:", f, g)
	*/

	showWelcome()

	showName := getName()
	showNames(showName)

	cgpa := getCgpa()
	printCgpa(cgpa)
	scholarshipEligibility(cgpa)
	var a int
	var b int
	sum := getTwoNumbers(a, b)
	fmt.Println("Sum is:", sum)
}
