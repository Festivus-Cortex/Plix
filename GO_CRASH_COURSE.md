# Go Language Crash Course

A comprehensive guide for advanced developers learning Go (Golang).

## Table of Contents
1. [Core Philosophy](#core-philosophy)
2. [Basic Syntax](#basic-syntax)
3. [Types & Variables](#types--variables)
4. [Functions](#functions)
5. [Structs & Methods](#structs--methods)
6. [Interfaces](#interfaces)
7. [Concurrency (Goroutines & Channels)](#concurrency-goroutines--channels)
8. [Error Handling](#error-handling)
9. [Packages & Modules](#packages--modules)
10. [Advanced Features](#advanced-features)
11. [Best Practices](#best-practices)
12. [Resources](#resources)

---

## Core Philosophy

Go was designed with these principles:
- **Simplicity**: Minimal syntax, no inheritance, no generics (until 1.18+)
- **Explicit over implicit**: No hidden behavior, clear error handling
- **Concurrency first**: Built-in goroutines and channels
- **Fast compilation**: Compiles to single binary, no VM
- **Opinionated**: `gofmt` enforces style, `go vet` catches issues

---

## Basic Syntax

### Hello World
```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

### Package Declaration
- `package main` = executable program
- Other packages = libraries
- Files in same directory = same package

### Imports
```go
import (
    "fmt"
    "math"
    "strings"
)

// Or single import
import "fmt"
```

---

## Types & Variables

### Variable Declaration
```go
// Explicit type
var x int = 10

// Type inference
var y = 20
var z string = "hello"

// Short declaration (inside functions only)
a := 30
b := "world"

// Multiple variables
var (
    name string = "Go"
    version int = 1
)

// Zero values (defaults)
var i int        // 0
var f float64    // 0.0
var s string     // ""
var b bool       // false
var p *int       // nil
```

### Basic Types
```go
// Numeric
int, int8, int16, int32, int64
uint, uint8, uint16, uint32, uint64
float32, float64
complex64, complex128
byte  // alias for uint8
rune  // alias for int32 (Unicode code point)

// Boolean
bool

// String
string  // immutable, UTF-8 encoded
```

### Arrays & Slices
```go
// Array (fixed size)
var arr [5]int
arr := [5]int{1, 2, 3, 4, 5}
arr := [...]int{1, 2, 3}  // size inferred

// Slice (dynamic array, most common)
slice := []int{1, 2, 3}
slice := make([]int, 5)        // length 5
slice := make([]int, 5, 10)    // length 5, capacity 10

// Slice operations
slice = append(slice, 4)
slice = slice[1:3]  // slicing (doesn't copy)
len(slice)
cap(slice)
```

### Maps
```go
// Declaration
m := make(map[string]int)
m := map[string]int{
    "one": 1,
    "two": 2,
}

// Operations
m["three"] = 3
value := m["one"]
value, exists := m["four"]  // exists = false if not found
delete(m, "two")
```

### Pointers
```go
x := 10
p := &x        // address of x
*p = 20        // dereference and assign
fmt.Println(x) // 20

// No pointer arithmetic (unlike C)
```

---

## Functions

### Basic Function
```go
func add(a int, b int) int {
    return a + b
}

// Shorthand for same type parameters
func add(a, b int) int {
    return a + b
}
```

### Multiple Return Values
```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
    }
    return a / b, nil
}

// Named return values
func calculate(x, y int) (sum int, product int) {
    sum = x + y
    product = x * y
    return  // naked return
}
```

### Variadic Functions
```go
func sum(numbers ...int) int {
    total := 0
    for _, n := range numbers {
        total += n
    }
    return total
}

sum(1, 2, 3, 4)  // 10
```

### Functions as Values
```go
// Function type
type Operation func(int, int) int

var op Operation = func(a, b int) int {
    return a + b
}

// Higher-order functions
func apply(fn func(int) int, x int) int {
    return fn(x)
}
```

### Closures
```go
func counter() func() int {
    i := 0
    return func() int {
        i++
        return i
    }
}

c := counter()
c()  // 1
c()  // 2
```

---

## Structs & Methods

### Struct Definition
```go
type Person struct {
    Name string
    Age  int
    // Uppercase = exported (public)
    // Lowercase = unexported (private)
}

// Initialization
p := Person{Name: "Alice", Age: 30}
p := Person{"Alice", 30}  // positional
p := Person{Name: "Bob"}  // Age defaults to 0
```

### Methods
```go
// Value receiver (copy)
func (p Person) Greet() string {
    return fmt.Sprintf("Hello, I'm %s", p.Name)
}

// Pointer receiver (modify original)
func (p *Person) Birthday() {
    p.Age++
}

// Usage
person := Person{Name: "Alice", Age: 30}
person.Greet()    // value receiver
person.Birthday() // pointer receiver (Go automatically converts)
```

### Embedded Structs (Composition)
```go
type Animal struct {
    Name string
}

func (a Animal) Speak() {
    fmt.Println("Some sound")
}

type Dog struct {
    Animal  // embedded, not Animal Animal
    Breed string
}

dog := Dog{
    Animal: Animal{Name: "Rex"},
    Breed: "Labrador",
}
dog.Speak()  // method promotion
```

---

## Interfaces

### Interface Definition
```go
type Speaker interface {
    Speak() string
}

// Implicit implementation (duck typing)
type Dog struct{}

func (d Dog) Speak() string {
    return "Woof!"
}

type Cat struct{}

func (c Cat) Speak() string {
    return "Meow!"
}

// Usage
var s Speaker = Dog{}
fmt.Println(s.Speak())
```

### Empty Interface
```go
// interface{} or any (Go 1.18+)
func printAnything(v interface{}) {
    fmt.Println(v)
}

// Type assertion
var i interface{} = "hello"
s := i.(string)      // panic if wrong type
s, ok := i.(string)  // safe assertion
```

### Type Switch
```go
func describe(i interface{}) {
    switch v := i.(type) {
    case int:
        fmt.Printf("Integer: %d\n", v)
    case string:
        fmt.Printf("String: %s\n", v)
    default:
        fmt.Printf("Unknown type\n")
    }
}
```

### Interface Composition
```go
type Reader interface {
    Read([]byte) (int, error)
}

type Writer interface {
    Write([]byte) (int, error)
}

type ReadWriter interface {
    Reader
    Writer
}
```

---

## Concurrency (Goroutines & Channels)

### Goroutines
```go
// Lightweight threads managed by Go runtime
go func() {
    fmt.Println("Running in goroutine")
}()

// Example
func main() {
    go sayHello("Alice")
    go sayHello("Bob")
    time.Sleep(time.Second)  // wait for goroutines
}

func sayHello(name string) {
    fmt.Printf("Hello, %s!\n", name)
}
```

### Channels
```go
// Unbuffered channel (synchronous)
ch := make(chan int)

// Send
ch <- 42

// Receive
value := <-ch

// Buffered channel
ch := make(chan int, 10)  // buffer size 10
```

### Channel Patterns

#### Basic Communication
```go
func main() {
    ch := make(chan string)
    
    go func() {
        ch <- "Hello from goroutine"
    }()
    
    msg := <-ch
    fmt.Println(msg)
}
```

#### Range over Channel
```go
func producer(ch chan<- int) {
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch)  // close to signal no more values
}

func consumer(ch <-chan int) {
    for v := range ch {
        fmt.Println(v)
    }
}
```

#### Select Statement
```go
select {
case msg1 := <-ch1:
    fmt.Println("Received from ch1:", msg1)
case msg2 := <-ch2:
    fmt.Println("Received from ch2:", msg2)
case <-time.After(time.Second):
    fmt.Println("Timeout")
default:
    fmt.Println("No message ready")
}
```

#### Worker Pool Pattern
```go
func worker(id int, jobs <-chan int, results chan<- int) {
    for j := range jobs {
        fmt.Printf("Worker %d processing job %d\n", id, j)
        results <- j * 2
    }
}

func main() {
    jobs := make(chan int, 100)
    results := make(chan int, 100)
    
    // Start workers
    for w := 1; w <= 3; w++ {
        go worker(w, jobs, results)
    }
    
    // Send jobs
    for j := 1; j <= 5; j++ {
        jobs <- j
    }
    close(jobs)
    
    // Collect results
    for r := 1; r <= 5; r++ {
        fmt.Println(<-results)
    }
}
```

### Sync Package
```go
import "sync"

// WaitGroup
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    // work
}()
wg.Wait()

// Mutex
var mu sync.Mutex
mu.Lock()
// critical section
mu.Unlock()

// RWMutex (readers-writer lock)
var rwmu sync.RWMutex
rwmu.RLock()  // multiple readers
rwmu.RUnlock()
rwmu.Lock()   // single writer
rwmu.Unlock()
```

---

## Error Handling

### Error Interface
```go
type error interface {
    Error() string
}
```

### Creating Errors
```go
import "errors"
import "fmt"

// Simple error
err := errors.New("something went wrong")

// Formatted error
err := fmt.Errorf("invalid input: %d", value)

// Custom error type
type MyError struct {
    Code    int
    Message string
}

func (e *MyError) Error() string {
    return fmt.Sprintf("Error %d: %s", e.Code, e.Message)
}
```

### Error Handling Pattern
```go
result, err := doSomething()
if err != nil {
    // handle error
    return err
}
// use result
```

### Error Wrapping (Go 1.13+)
```go
import "fmt"

if err != nil {
    return fmt.Errorf("failed to process: %w", err)
}

// Unwrap
originalErr := errors.Unwrap(wrappedErr)

// Is (check error type)
if errors.Is(err, os.ErrNotExist) {
    // handle
}

// As (extract error type)
var myErr *MyError
if errors.As(err, &myErr) {
    // use myErr
}
```

---

## Packages & Modules

### Module System (Go 1.11+)
```bash
# Initialize module
go mod init example.com/myproject

# Add dependency
go get github.com/gin-gonic/gin

# Update dependencies
go get -u ./...

# Tidy (remove unused)
go mod tidy
```

### Package Structure
```
project/
├── go.mod
├── main.go
├── internal/          # private to this module
│   └── utils/
│       └── helper.go
├── pkg/               # public packages
│   └── api/
│       └── client.go
└── cmd/               # executables
    └── server/
        └── main.go
```

### Package Visibility
```go
// Uppercase = exported (public)
func PublicFunction() {}

// Lowercase = unexported (private)
func privateFunction() {}
```

---

## Advanced Features

### Generics (Go 1.18+)
```go
// Generic function
func Swap[T any](a, b T) (T, T) {
    return b, a
}

// Generic type
type Stack[T any] struct {
    items []T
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

// Usage
intStack := &Stack[int]{}
intStack.Push(1)
intStack.Push(2)
```

### Type Constraints
```go
// Constraint interface
type Numeric interface {
    int | int64 | float64
}

func Sum[T Numeric](numbers []T) T {
    var total T
    for _, n := range numbers {
        total += n
    }
    return total
}
```

### Defer
```go
// Execute at end of function
func example() {
    file, err := os.Open("file.txt")
    if err != nil {
        return
    }
    defer file.Close()  // always closes, even on panic
    
    // Multiple defers execute in LIFO order
    defer fmt.Println("First")
    defer fmt.Println("Second")  // prints first
}
```

### Panic & Recover
```go
// Panic (unrecoverable error)
panic("something went wrong")

// Recover (catch panic)
func safeFunction() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered from:", r)
        }
    }()
    panic("panic!")
}
```

### Reflection
```go
import "reflect"

func inspect(v interface{}) {
    t := reflect.TypeOf(v)
    v := reflect.ValueOf(v)
    
    fmt.Println("Type:", t.Name())
    fmt.Println("Kind:", t.Kind())
    fmt.Println("Value:", v)
}
```

### Context (Cancellation & Timeouts)
```go
import "context"

// With cancellation
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

// With timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// With deadline
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()

// Check context
select {
case <-ctx.Done():
    return ctx.Err()
default:
    // continue
}
```

---

## Best Practices

### 1. Error Handling
- Always check errors
- Return errors, don't ignore them
- Wrap errors with context
- Use `errors.Is` and `errors.As` for error checking

### 2. Concurrency
- Prefer channels over shared memory
- Use `select` for non-blocking operations
- Always close channels when done
- Use `sync.WaitGroup` to wait for goroutines

### 3. Naming Conventions
- Exported: PascalCase (`PublicFunction`)
- Unexported: camelCase (`privateFunction`)
- Constants: PascalCase or ALL_CAPS
- Interfaces: Usually end with `-er` (`Reader`, `Writer`)

### 4. Code Organization
- Keep packages focused and small
- Use `internal/` for private code
- Group related functionality
- Document exported functions/types

### 5. Performance
- Use slices over arrays (usually)
- Preallocate slices when size is known: `make([]int, 0, capacity)`
- Use `strings.Builder` for string concatenation
- Profile before optimizing

### 6. Testing
```go
// Test file: *_test.go
func TestFunction(t *testing.T) {
    result := Function(2, 3)
    if result != 5 {
        t.Errorf("Expected 5, got %d", result)
    }
}

// Benchmarks
func BenchmarkFunction(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Function(2, 3)
    }
}

// Table-driven tests
func TestAdd(t *testing.T) {
    tests := []struct {
        a, b, expected int
    }{
        {1, 2, 3},
        {0, 0, 0},
        {-1, 1, 0},
    }
    
    for _, tt := range tests {
        result := Add(tt.a, tt.b)
        if result != tt.expected {
            t.Errorf("Add(%d, %d) = %d; expected %d", 
                tt.a, tt.b, result, tt.expected)
        }
    }
}
```

### 7. Common Idioms
```go
// Check if key exists in map
if value, ok := m[key]; ok {
    // use value
}

// Interface satisfaction check
var _ MyInterface = (*MyType)(nil)

// String method for custom types
func (p Person) String() string {
    return fmt.Sprintf("Person{Name: %s, Age: %d}", p.Name, p.Age)
}
```

---

## Resources

### Official
- **Go Tour**: https://go.dev/tour/ - Interactive tutorial
- **Effective Go**: https://go.dev/doc/effective_go - Best practices
- **Go Blog**: https://go.dev/blog/ - Latest updates
- **Go Spec**: https://go.dev/ref/spec - Language specification

### Learning
- **Go by Example**: https://gobyexample.com/ - Code examples
- **Awesome Go**: https://awesome-go.com/ - Curated list
- **Go Wiki**: https://github.com/golang/go/wiki - Community wiki

### Tools
- **gofmt**: Format code (`go fmt`)
- **go vet**: Static analysis (`go vet`)
- **golint**: Linter (deprecated, use golangci-lint)
- **golangci-lint**: Fast linters runner
- **delve**: Debugger

### Key Commands
```bash
go build          # Compile
go run            # Compile and run
go test           # Run tests
go test -v        # Verbose tests
go test -bench=.  # Run benchmarks
go fmt ./...      # Format all
go vet ./...      # Check all
go mod tidy       # Clean dependencies
go get -u ./...   # Update dependencies
```

---

## Quick Reference

### Type Conversions
```go
i := 42
f := float64(i)
s := strconv.Itoa(i)        // int to string
i, _ := strconv.Atoi(s)     // string to int
```

### String Operations
```go
import "strings"

strings.Contains(s, substr)
strings.HasPrefix(s, prefix)
strings.HasSuffix(s, suffix)
strings.Split(s, ",")
strings.Join([]string{"a", "b"}, ",")
strings.TrimSpace(s)
```

### File I/O
```go
import "os"
import "io/ioutil"

// Read entire file
data, err := ioutil.ReadFile("file.txt")

// Write file
err := ioutil.WriteFile("file.txt", data, 0644)

// Open file
file, err := os.Open("file.txt")
defer file.Close()
```

### JSON
```go
import "encoding/json"

type Person struct {
    Name string `json:"name"`
    Age  int    `json:"age"`
}

// Marshal
data, err := json.Marshal(person)

// Unmarshal
var person Person
err := json.Unmarshal(data, &person)
```

---

## Summary

Go is designed for:
- **Simplicity**: Minimal syntax, easy to read
- **Concurrency**: Goroutines and channels built-in
- **Performance**: Fast compilation, efficient runtime
- **Reliability**: Strong typing, explicit error handling
- **Tooling**: Excellent standard library and tools

Key takeaways:
1. Use slices, not arrays (usually)
2. Prefer composition over inheritance
3. Interfaces are implicit (duck typing)
4. Errors are values, handle them explicitly
5. Channels for communication, mutexes for shared state
6. Use `defer` for cleanup
7. Test everything, Go makes it easy

Happy coding in Go! 🚀

