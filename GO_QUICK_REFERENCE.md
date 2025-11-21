# Go Quick Reference Cheat Sheet

A quick lookup guide for Go syntax and common patterns.

## Variable Declaration

```go
var x int = 10
var y = 20
z := 30                    // short declaration (function scope only)
var a, b int = 1, 2
c, d := 3, 4
```

## Types

```go
int, int8, int16, int32, int64
uint, uint8, uint16, uint32, uint64
float32, float64
complex64, complex128
bool
string
byte  // uint8
rune  // int32
```

## Slices & Arrays

```go
arr := [5]int{1, 2, 3, 4, 5}      // array
slice := []int{1, 2, 3}           // slice
slice := make([]int, 5, 10)       // len=5, cap=10
slice = append(slice, 4)
sub := slice[1:3]                 // slicing
len(slice), cap(slice)
```

## Maps

```go
m := make(map[string]int)
m := map[string]int{"a": 1, "b": 2}
m["c"] = 3
val, ok := m["a"]                 // ok = exists
delete(m, "a")
```

## Functions

```go
func add(a, b int) int { return a + b }
func div(a, b float64) (float64, error) { ... }
func sum(nums ...int) int { ... }  // variadic
```

## Structs

```go
type Person struct {
    Name string
    Age  int
}
p := Person{Name: "Alice", Age: 30}
p := Person{"Alice", 30}          // positional
```

## Methods

```go
func (p Person) Greet() string { ... }      // value receiver
func (p *Person) Birthday() { ... }         // pointer receiver
```

## Interfaces

```go
type Speaker interface {
    Speak() string
}
// Implicit implementation - no explicit "implements"
```

## Pointers

```go
x := 10
p := &x        // address
*p = 20        // dereference
```

## Control Flow

```go
// If
if x > 0 { ... }
if err != nil { ... }

// For
for i := 0; i < 10; i++ { ... }
for i < 10 { ... }                // while loop
for _, v := range slice { ... }   // range

// Switch
switch x {
case 1:
    ...
default:
    ...
}
```

## Error Handling

```go
result, err := doSomething()
if err != nil {
    return err
}
// Use result

// Create errors
err := errors.New("message")
err := fmt.Errorf("format: %v", value)
```

## Goroutines

```go
go func() {
    // concurrent code
}()
```

## Channels

```go
ch := make(chan int)              // unbuffered
ch := make(chan int, 10)          // buffered
ch <- 42                          // send
val := <-ch                       // receive
close(ch)                         // close
for v := range ch { ... }         // range over channel
```

## Select

```go
select {
case msg := <-ch1:
    ...
case msg := <-ch2:
    ...
case <-time.After(1 * time.Second):
    ...
default:
    ...
}
```

## Sync

```go
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    ...
}()
wg.Wait()

var mu sync.Mutex
mu.Lock()
// critical section
mu.Unlock()
```

## Defer

```go
defer file.Close()                // executes at function end (LIFO)
```

## Panic & Recover

```go
panic("message")
defer func() {
    if r := recover(); r != nil {
        // handle panic
    }
}()
```

## Type Assertions

```go
val, ok := i.(string)             // safe assertion
switch v := i.(type) {            // type switch
case string:
    ...
}
```

## JSON

```go
data, _ := json.Marshal(obj)
json.Unmarshal(data, &obj)
```

## Context

```go
ctx, cancel := context.WithCancel(context.Background())
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()
```

## Generics (Go 1.18+)

```go
func Swap[T any](a, b T) (T, T) { return b, a }
type Stack[T any] struct { items []T }
```

## Common Patterns

```go
// Check map key
if val, ok := m[key]; ok { ... }

// String method
func (p Person) String() string {
    return fmt.Sprintf("Person{Name: %s}", p.Name)
}

// Interface satisfaction check
var _ MyInterface = (*MyType)(nil)
```

## Package Visibility

- **Uppercase** = exported (public)
- **Lowercase** = unexported (private)

## Common Commands

```bash
go build              # compile
go run file.go        # compile & run
go test               # run tests
go fmt ./...          # format
go vet ./...          # static analysis
go mod init           # init module
go get package        # add dependency
go mod tidy           # clean deps
```

## Zero Values

```go
int          → 0
float64      → 0.0
string       → ""
bool         → false
pointer      → nil
slice        → nil
map          → nil
channel      → nil
interface{}  → nil
```

