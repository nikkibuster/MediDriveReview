package inventory

import (
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func work(svc Inventory, item ReserveItem, succeeded, failed *atomic.Int32) {
	// Emulate heavy operation
	time.Sleep(time.Duration(rand.Int64N(5)) * time.Second)
	if err := svc.Reserve(item.ProductID, item.Quantity); err != nil {
		failed.Add(1)
		return
	}

	succeeded.Add(1)
}

func inventoryReserveTestFunc(svc Inventory, item ReserveItem) (int, int) {
	var (
		wg        sync.WaitGroup
		succeeded atomic.Int32
		failed    atomic.Int32
	)

	for range 200 {
		wg.Go(func() {
			work(svc, item, &succeeded, &failed)
		})
	}

	wg.Wait()

	return int(succeeded.Load()), int(failed.Load())
}

func TestReserve_ConcurrentOversell(t *testing.T) {
	// Product has 100 stock
	// 200 goroutines each try to reserve 1
	// With race condition: some succeed even when they shouldn't
	// With proper locking: exactly 100 succeed, 100 fail

	productID := "A"

	srv := &SafeInventoryService{
		products: map[string]*Product{
			productID: {
				ID:    productID,
				Stock: 100,
			},
		},
	}

	succeeded, failed := inventoryReserveTestFunc(srv, ReserveItem{ProductID: productID, Quantity: 1})

	assert.Equal(t, 100, succeeded)
	assert.Equal(t, 100, failed)
	assert.Equal(t, 0, srv.GetStock(productID))
}

func inventoryReserveMultipleTest(srv Inventory, workers int, items []ReserveItem) int {
	var (
		wg     sync.WaitGroup
		failed atomic.Int32
	)

	for range workers {
		wg.Go(func() {
			if err := srv.ReserveMultiple(items); err != nil {
				failed.Add(1)
			}
		})
	}

	wg.Wait()

	return int(failed.Load())
}

func TestReserveMultiple_Atomicity(t *testing.T) {
	// Product A: 10 stock, Product B: 5 stock
	// Try to reserve 8 of A and 8 of B
	// Should fail entirely (B doesn't have enough)
	// Both A and B should remain unchanged

	reserveFailedItems := []ReserveItem{
		{ProductID: "A", Quantity: 8},
		{ProductID: "B", Quantity: 8},
	}

	reserveSuccessItems := []ReserveItem{
		{ProductID: "A", Quantity: 10},
		{ProductID: "B", Quantity: 5},
	}

	reservedSuccessProducts := map[string]*Product{
		"A": {},
		"B": {},
	}

	initialProducts := map[string]*Product{
		"A": {Stock: 10},
		"B": {Stock: 5},
	}

	copyProducts := func(items map[string]*Product) map[string]*Product {
		result := make(map[string]*Product)

		for key, value := range items {
			result[key] = &Product{Stock: value.Stock}
		}

		return result
	}

	t.Run("SafeFailed", func(t *testing.T) {
		srv := &SafeInventoryService{
			products: copyProducts(initialProducts),
		}

		workers := 2 + rand.IntN(8)

		failed := inventoryReserveMultipleTest(srv, workers, reserveFailedItems)
		assert.Equal(t, workers, failed)
		assert.Equal(t, initialProducts, srv.products)
	})

	t.Run("SafeSuccess", func(t *testing.T) {
		srv := &SafeInventoryService{
			products: copyProducts(initialProducts),
		}

		workers := 2 + rand.IntN(8)

		failed := inventoryReserveMultipleTest(srv, workers, reserveSuccessItems)
		assert.Equal(t, workers-1, failed)
		assert.Equal(t, reservedSuccessProducts, srv.products)
	})
}
