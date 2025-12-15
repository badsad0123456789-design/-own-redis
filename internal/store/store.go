package store

import (
	"sync"
	"time"
)

// Value представляет значение в хранилище с возможностью истечения срока
type Value struct {
	data       string    // Данные значения
	expiration time.Time // Время истечения срока действия
}

// Store представляет потокобезопасное хранилище ключ-значение
type Store struct {
	mu    sync.RWMutex     // Мьютекс для конкурентного доступа
	items map[string]Value // Карта для хранения данных
}

// NewStore создает новое хранилище
func NewStore() *Store {
	return &Store{
		items: make(map[string]Value),
	}
}

// Set устанавливает значение по ключу с опциональным TTL
func (s *Store) Set(key, value string, ttl int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	val := Value{data: value}
	if ttl > 0 {
		val.expiration = time.Now().Add(time.Duration(ttl) * time.Millisecond)
	}
	s.items[key] = val
}

// Get получает значение по ключу
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	val, exists := s.items[key]
	if !exists {
		return "", false
	}

	// Проверяем, не истек ли срок действия
	if !val.expiration.IsZero() && time.Now().After(val.expiration) {
		s.mu.RUnlock()
		s.mu.Lock()
		delete(s.items, key)
		s.mu.Unlock()
		s.mu.RLock()
		return "", false
	}

	return val.data, true
}

// Delete удаляет ключ из хранилища
func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, key)
}

// Cleanup удаляет все истекшие ключи
func (s *Store) Cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for key, val := range s.items {
		if !val.expiration.IsZero() && now.After(val.expiration) {
			delete(s.items, key)
		}
	}
}

// Exists проверяет существование ключа
func (s *Store) Exists(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	val, exists := s.items[key]
	if !exists {
		return false
	}

	// Проверяем, не истек ли срок
	if !val.expiration.IsZero() && time.Now().After(val.expiration) {
		return false
	}

	return true
}
