package inventory

import (
	"fmt"
	"sync"
)

type Inventory interface {
	GetStock(productID string) int
	Reserve(productID string, quantity int) error
	ReserveMultiple(items []ReserveItem) error
}

var (
	ErrInsufficientStock = fmt.Errorf("insufficient_stock")
	ErrProductNotFound   = fmt.Errorf("product_not_found")
)

type ReserveItem struct {
	ProductID string
	Quantity  int
}

type Product struct {
	ID    string
	Name  string
	Stock int
}

var _ Inventory = &SafeInventoryService{}

type SafeInventoryService struct {
	mu       sync.RWMutex
	products map[string]*Product
}

func (s *SafeInventoryService) GetStock(productID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	product := s.products[productID]
	if product == nil {
		return 0
	}

	return product.Stock
}

func (s *SafeInventoryService) checkStockAndGetProduct(productID string, quantity int) (*Product, error) {
	product := s.products[productID]
	if product == nil {
		return nil, ErrProductNotFound
	}

	if product.Stock < quantity {
		return nil, ErrInsufficientStock
	}

	return product, nil
}

func (s *SafeInventoryService) Reserve(productID string, quantity int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	product, err := s.checkStockAndGetProduct(productID, quantity)
	if err != nil {
		return err
	}

	product.Stock -= quantity

	return nil
}

func (s *SafeInventoryService) ReserveMultiple(items []ReserveItem) error {
	rollbacks := make([]ReserveItem, 0, len(items))

	for _, item := range items {
		if err := s.Reserve(item.ProductID, item.Quantity); err != nil {
			s.reserveRollbackAll(rollbacks)
			return err
		}

		rollbacks = append(rollbacks, item)
	}

	return nil
}

func (s *SafeInventoryService) reserveRollbackAll(items []ReserveItem) {
	for _, item := range items {
		s.reserveRollback(item.ProductID, item.Quantity)
	}
}

func (s *SafeInventoryService) reserveRollback(productID string, quantity int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	product := s.products[productID]
	product.Stock += quantity
}
