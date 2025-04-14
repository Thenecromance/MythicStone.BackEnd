package raiderio

import "sync"

type ConcurrentSet[T comparable] struct {
	mu    sync.RWMutex
	items map[T]struct{}
}

func NewConcurrentSet[T comparable]() *ConcurrentSet[T] {
	return &ConcurrentSet[T]{
		items: make(map[T]struct{}),
	}
}

// Add 添加元素，返回是否为新元素
func (s *ConcurrentSet[T]) Add(item T) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.items[item]; exists {
		return false
	}
	s.items[item] = struct{}{}
	return true
}

// Contains 检查元素是否存在
func (s *ConcurrentSet[T]) Contains(item T) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.items[item]
	return exists
}

// GetAll 获取所有唯一元素（有序版需额外处理）
func (s *ConcurrentSet[T]) GetAll() []T {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]T, 0, len(s.items))
	for item := range s.items {
		result = append(result, item)
	}
	return result
}
