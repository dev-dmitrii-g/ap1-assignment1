package main

import (
	"fmt"
	"slices"
	"strconv"
)

type Money int

func (m Money) String() string {
	s := strconv.Itoa(int(m))
	for i := len(s) - 3; i > 0; i -= 3 {
		if s[i-1] == '-' {
			break
		}
		s = s[:i] + " " + s[i:]
	}
	return s + " KZT"
}

const MaxBooks = 3
const FinePerDay Money = 100

type Account struct {
	Name     string
	Borrowed []int
	Fines    Money
}

// Borrow needs a pointer receiver (*Account) because it modifies the Account's
// Borrowed slice; with a value receiver it would only modify a copy.
// String works with a value receiver (Account) because it only reads fields and
// does not mutate the struct, allowing it to be called on both values and pointers.
func (a *Account) Borrow(id int) error {
	if a.Fines > 0 {
		return fmt.Errorf("%s has unpaid fines of %s", a.Name, a.Fines)
	}
	if len(a.Borrowed) >= MaxBooks {
		return fmt.Errorf("%s has reached the limit of %d books", a.Name, MaxBooks)
	}
	if slices.Contains(a.Borrowed, id) {
		return fmt.Errorf("book %d is already borrowed by %s", id, a.Name)
	}
	a.Borrowed = append(a.Borrowed, id)
	return nil
}

func (a *Account) Return(id, daysLate int) error {
	idx := slices.Index(a.Borrowed, id)
	if idx == -1 {
		return fmt.Errorf("%s has not borrowed book %d", a.Name, id)
	}
	a.Borrowed = slices.Delete(a.Borrowed, idx, idx+1)
	if daysLate > 0 {
		a.Fines += Money(daysLate) * FinePerDay
	}
	return nil
}

func (a *Account) Pay(amount Money) (change Money, err error) {
	if amount < 0 {
		return 0, fmt.Errorf("payment amount cannot be negative: %s", amount)
	}
	if amount > a.Fines {
		change = amount - a.Fines
		a.Fines = 0
		return change, nil
	}
	a.Fines -= amount
	return 0, nil
}

func (a Account) String() string {
	return fmt.Sprintf("%s: %d book(s) %v, fines %s", a.Name, len(a.Borrowed), a.Borrowed, a.Fines)
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n", Money(1250000), Money(-500), Money(0), Money(999))

	aruzhan := Account{Name: "Aruzhan"}

	for _, id := range []int{101, 205, 101, 310, 412} {
		if err := aruzhan.Borrow(id); err != nil {
			fmt.Println("error:", err)
		}
	}
	fmt.Println(aruzhan)

	if err := aruzhan.Return(205, 4); err != nil {
		fmt.Println("error:", err)
	}
	if err := aruzhan.Return(999, 0); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println(aruzhan)

	if err := aruzhan.Borrow(500); err != nil {
		fmt.Println("error:", err)
	}

	change, err := aruzhan.Pay(300)
	fmt.Printf("paid %s, change: %s %v\n", Money(300), change, err)

	change, err = aruzhan.Pay(1000)
	fmt.Printf("paid %s, change: %s %v\n", Money(1000), change, err)

	if err := aruzhan.Borrow(500); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println(aruzhan)
}
