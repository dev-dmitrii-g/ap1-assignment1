package main

import (
	"fmt"
	"strings"
)

func Factorize(n int) string {
	if n < 2 {
		return fmt.Sprintf("%d has no prime factors", n)
	}

	base_n := n

	var res []string

	for p := 2; p*p <= n; p++ {
		if n%p == 0 {
			c := 0
			for n%p == 0 {
				n /= p
				c++
			}
			if c > 1 {
				res = append(res, fmt.Sprintf("%d^%d", p, c))
			} else {
				res = append(res, fmt.Sprintf("%d", p))
			}
		}
	}

	if n > 1 {
		res = append(res, fmt.Sprintf("%d", n))
	}

	return fmt.Sprintf("%d = ", base_n) + strings.Join(res, " * ")
}

func IsPerfect(n int) bool {
	if n < 2 {
		return false
	}

	sum := 1

	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			sum += d
			if d != n/d {
				sum += n / d
			}
		}
	}

	return sum == n
}

func isArmstrong(n int) bool {
	if n < 0 {
		return false
	}
	if n == 0 {
		return true
	}

	digits := 0
	for temp := n; temp > 0; temp /= 10 {
		digits++
	}

	sum := 0
	for temp := n; temp > 0; temp /= 10 {
		d := temp % 10

		power := 1
		for i := 0; i < digits; i++ {
			power *= d
		}

		sum += power
	}

	return sum == n
}

func main() {
	for _, n := range []int{360, 97, 1001, 1024, 1} {
		fmt.Println(Factorize(n))
	}

	const cap = 10000
	var perfects []int
	var armstrongs []int

	for i := 1; i <= cap; i++ {
		if IsPerfect(i) {
			perfects = append(perfects, i)
		}
		if isArmstrong(i) {
			armstrongs = append(armstrongs, i)
		}
	}

	fmt.Printf("Perfect numbers up to %d: ", cap)
	for i, n := range perfects {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(n)
	}
	fmt.Println()

	fmt.Printf("Armstrong numbers up to %d: ", cap)
	for i, n := range armstrongs {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(n)
	}
	fmt.Println()
}
