package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ============================================================================
// STRUCTS & METHODS
// ============================================================================

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// Value receiver method
func (p Person) Greet() string {
	return fmt.Sprintf("Hello, I'm %s, age %d", p.Name, p.Age)
}

// Pointer receiver method (can modify)
func (p *Person) HaveBirthday() {
	p.Age++
}

// ============================================================================
// INTERFACES
// ============================================================================

type Speaker interface {
	Speak() string
}

func (p Person) Speak() string {
	return fmt.Sprintf("%s says hello", p.Name)
}

// ============================================================================
// GENERICS (Go 1.18+)
// ============================================================================

type Stack[T any] struct {
	items []T
}

func NewStack[T any]() *Stack[T] {
	return &Stack[T]{items: make([]T, 0)}
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}

// ============================================================================
// ERROR HANDLING
// ============================================================================

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}

func validatePerson(p Person) error {
	if p.Name == "" {
		return &ValidationError{
			Field:   "name",
			Message: "cannot be empty",
		}
	}
	if p.Age < 0 {
		return &ValidationError{
			Field:   "age",
			Message: "cannot be negative",
		}
	}
	return nil
}

// ============================================================================
// CONCURRENCY EXAMPLES
// ============================================================================

// Basic goroutine
func exampleGoroutine() {
	fmt.Println("\n=== Goroutine Example ===")
	go func(name string) {
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("Goroutine says: Hello from %s\n", name)
	}("Alice")

	time.Sleep(200 * time.Millisecond) // Wait for goroutine
}

// Channel communication
func exampleChannels() {
	fmt.Println("\n=== Channel Example ===")
	ch := make(chan string)

	go func() {
		ch <- "Message 1"
		ch <- "Message 2"
		close(ch)
	}()

	for msg := range ch {
		fmt.Println("Received:", msg)
	}
}

// Select statement
func exampleSelect() {
	fmt.Println("\n=== Select Example ===")
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch1 <- "from channel 1"
	}()

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch2 <- "from channel 2"
	}()

	select {
	case msg := <-ch1:
		fmt.Println("Got:", msg)
	case msg := <-ch2:
		fmt.Println("Got:", msg)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("Timeout")
	}
}

// Worker pool pattern
func exampleWorkerPool() {
	fmt.Println("\n=== Worker Pool Example ===")
	jobs := make(chan int, 5)
	results := make(chan int, 5)

	// Start 3 workers
	for w := 1; w <= 3; w++ {
		go func(id int) {
			for j := range jobs {
				fmt.Printf("Worker %d processing job %d\n", id, j)
				time.Sleep(50 * time.Millisecond) // Simulate work
				results <- j * 2
			}
		}(w)
	}

	// Send jobs
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)

	// Collect results
	for r := 1; r <= 5; r++ {
		fmt.Printf("Result: %d\n", <-results)
	}
}

// WaitGroup example
func exampleWaitGroup() {
	fmt.Println("\n=== WaitGroup Example ===")
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Worker %d starting\n", id)
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("Worker %d done\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("All workers completed")
}

// Mutex example
func exampleMutex() {
	fmt.Println("\n=== Mutex Example ===")
	var (
		counter int
		mu      sync.Mutex
		wg      sync.WaitGroup
	)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}

	wg.Wait()
	fmt.Printf("Final counter value: %d\n", counter)
}

// ============================================================================
// CONTEXT EXAMPLE
// ============================================================================

func exampleContext() {
	fmt.Println("\n=== Context Example ===")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	ch := make(chan string)

	go func() {
		time.Sleep(150 * time.Millisecond) // Longer than timeout
		ch <- "result"
	}()

	select {
	case result := <-ch:
		fmt.Println("Got result:", result)
	case <-ctx.Done():
		fmt.Println("Context cancelled:", ctx.Err())
	}
}

// ============================================================================
// JSON EXAMPLE
// ============================================================================

func exampleJSON() {
	fmt.Println("\n=== JSON Example ===")
	person := Person{Name: "Alice", Age: 30}

	// Marshal to JSON
	data, err := json.Marshal(person)
	if err != nil {
		fmt.Printf("Error marshaling: %v\n", err)
		return
	}
	fmt.Println("JSON:", string(data))

	// Unmarshal from JSON
	var p2 Person
	err = json.Unmarshal(data, &p2)
	if err != nil {
		fmt.Printf("Error unmarshaling: %v\n", err)
		return
	}
	fmt.Printf("Unmarshaled: %+v\n", p2)
}

// ============================================================================
// DEFER & PANIC/RECOVER
// ============================================================================

func exampleDefer() {
	fmt.Println("\n=== Defer Example ===")
	defer fmt.Println("This runs last (LIFO order)")
	defer fmt.Println("This runs second")
	fmt.Println("This runs first")
}

func exampleRecover() {
	fmt.Println("\n=== Recover Example ===")
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered from panic: %v\n", r)
		}
	}()

	fmt.Println("About to panic...")
	panic("something went wrong!")
	fmt.Println("This won't execute")
}

// ============================================================================
// TYPE ASSERTIONS & SWITCHES
// ============================================================================

func exampleTypeAssertion() {
	fmt.Println("\n=== Type Assertion Example ===")
	var i interface{} = "hello"

	// Type assertion
	s, ok := i.(string)
	if ok {
		fmt.Printf("It's a string: %s\n", s)
	}

	// Type switch
	switch v := i.(type) {
	case string:
		fmt.Printf("String value: %s\n", v)
	case int:
		fmt.Printf("Integer value: %d\n", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
}

// ============================================================================
// MAIN FUNCTION
// ============================================================================

func main() {
	fmt.Println("=== Go Crash Course Examples ===\n")

	// Structs and methods
	person := Person{Name: "Bob", Age: 25}
	fmt.Println("Person:", person.Greet())
	person.HaveBirthday()
	fmt.Println("After birthday:", person.Greet())

	// Interface
	var speaker Speaker = person
	fmt.Println("Speaker:", speaker.Speak())

	// Generics
	stack := NewStack[int]()
	stack.Push(1)
	stack.Push(2)
	stack.Push(3)
	if val, ok := stack.Pop(); ok {
		fmt.Printf("Popped from stack: %d\n", val)
	}

	// Error handling
	if err := validatePerson(Person{Name: "", Age: 30}); err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			fmt.Printf("Validation error: %v\n", valErr)
		}
	}

	// Concurrency examples
	exampleGoroutine()
	exampleChannels()
	exampleSelect()
	exampleWorkerPool()
	exampleWaitGroup()
	exampleMutex()

	// Context
	exampleContext()

	// JSON
	exampleJSON()

	// Defer and recover
	exampleDefer()
	exampleRecover()

	// Type assertions
	exampleTypeAssertion()

	fmt.Println("\n=== Examples Complete ===")
}

