package main

import "fmt"

func main() {
	result := BouncingBall(3, 1, 1.5)
	fmt.Println(result)
}

func BouncingBall(h, bounce, window float64) int {
	if h <= 0 || bounce <= 0 || bounce >= 1 || window >= h {
		return -1
	}
	result := 1
	for {
		h = h * bounce
		if h > window {
			result += 2
		} else {
			break
		}
	}
	return result
}
