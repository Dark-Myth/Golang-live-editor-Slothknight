package main

import (
	"fmt"
	"sync"
)

// Greeter is an implicit interface
type Greeter interface {
	Greet() string
}

// EnglishGreeter implements Greeter implicitly
type EnglishGreeter struct{}

func (eg EnglishGreeter) Greet() string {
	return "Hello from EnglishGreeter"
}

// SpanishGreeter implements Greeter implicitly but is not used in main
type SpanishGreeter struct{}

func (sg SpanishGreeter) Greet() string {
	return "Hola from SpanishGreeter"
}

func greetSomeone(g Greeter) {
	fmt.Println(g.Greet())
}

// ConcurrencyDemo demonstrates various concurrency primitives.
func ConcurrencyDemo() {
	var mu sync.Mutex
	mu.Lock()

	ch := make(chan int, 1)
	go func() {}()

	ch <- 42
	<-ch

	mu.Unlock()
}

func main() {
	var g Greeter = EnglishGreeter{}
	greetSomeone(g)
	var s Greeter = SpanishGreeter{}
	greetSomeone(s)
	ConcurrencyDemo()
}
