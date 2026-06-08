## Race Condition 1: [GetStock](/internal/inventory/buggy.go#13)

- Code: `product := s.products[productID]`
- What happens: without mutex data of product can be modified in between of read, what will lead to unexpected results
- Production scenario:

```go
go func() {
    // some worker that checks stocks and if need order new batch of products
    stock := s.GetStock("A")
    if stock <= minPossibleStock {
        s.OrderProducts("A")
    }
} ()

go func () {
    // some worker that listen for incoming for new products
    s.ApplyStock("A", 100)
} ()
```

- Fix approach: Using mutex for accessing data (if reads are way more then writes can be used RWMutex)

## Race Condition 2: [Reserve](/internal/inventory/buggy.go#22)

- Code: product.Stock -= quantity
- What happens: write without mutex in parallel can rewrite same data multiple times
- Production scenario:

```go
go func () {
    // first customer order max from product stock
    s.Reserve("A", 100)
} ()

go func () {
    // second customer do same
    s.Reserve("A", 100)
} ()

// after this operations stock may be in dept
```

- Fix approach: Using read mutex for check if product exist and have available stock, and check and modify stock under write lock

## Race Condition 3: [ReserveMultiple](/internal/inventory/buggy.go#36)

- Code:

```go
	for _, item := range items {
		s.products[item.ProductID].Stock -= item.Quantity
	}
```

- What happens: after all checks another goroutine can reserve some of products and reserve all can lead to unexpected results
- Production scenario:

```go
go func() {
    // first customer order some products in one order
    s.ReserveMultiple([]ReserveItem{{ProductID: "A", Quantity: 8}, {ProductID: "B", Quantity: 8}})
} ()

go func() {
    // second customer do same
    s.ReserveMultiple([]ReserveItem{{ProductID: "B", Quantity: 8}, {ProductID: "C", Quantity: 8}})
} ()

// without mutex can be situation when for all customers check passed and all of them reserve in dept

```

- Fix approach: i think it`s nice situation for saga pattern local transactions with rollback/reverse operations under the mutex

## Race Condition 4: [SafeReserve](/internal/inventory/buggy.go#53)

- Code: var mu sync.Mutex
- What happens: create new mutex for each function call, not affect global state
- Production scenario:

```go
go func () {
    // first customer order max from product stock
    // create local mutex lock operations
    s.SafeReserve("A", 100)
} ()

go func () {
    // second customer do same
    s.Reserve("A", 100)
} ()

// after this operations stock may be in dept
```

- Fix approach: use global mutex or mutex as dependency in service
