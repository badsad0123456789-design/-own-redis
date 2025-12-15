package store

import (
	"testing"
	"time"
)

func TestStore_SetGet(t *testing.T) {
	store := NewStore()

	// Тест базового Set/Get
	store.Set("key1", "value1", 0)
	val, exists := store.Get("key1")

	if !exists {
		t.Error("Ключ должен существовать")
	}

	if val != "value1" {
		t.Errorf("Ожидалось 'value1', получено '%s'", val)
	}
}

func TestStore_GetNonExistent(t *testing.T) {
	store := NewStore()

	val, exists := store.Get("nonexistent")
	if exists {
		t.Error("Ключ не должен существовать")
	}

	if val != "" {
		t.Errorf("Ожидалась пустая строка, получено '%s'", val)
	}
}

func TestStore_SetWithTTL(t *testing.T) {
	store := NewStore()

	// Устанавливаем ключ с TTL 100ms
	store.Set("key", "value", 100)

	// Должен существовать сразу
	val, exists := store.Get("key")
	if !exists || val != "value" {
		t.Error("Ключ должен существовать сразу после установки")
	}

	// Ждем больше TTL
	time.Sleep(150 * time.Millisecond)

	// Теперь не должен существовать
	val, exists = store.Get("key")
	if exists {
		t.Error("Ключ не должен существовать после истечения TTL")
	}
}

func TestStore_Exists(t *testing.T) {
	store := NewStore()

	store.Set("key1", "value1", 0)
	store.Set("key2", "value2", 50)

	if !store.Exists("key1") {
		t.Error("key1 должен существовать")
	}

	if !store.Exists("key2") {
		t.Error("key2 должен существовать сразу")
	}

	time.Sleep(100 * time.Millisecond)

	if store.Exists("key2") {
		t.Error("key2 не должен существовать после истечения TTL")
	}
}

func TestStore_Delete(t *testing.T) {
	store := NewStore()

	store.Set("key", "value", 0)
	store.Delete("key")

	_, exists := store.Get("key")
	if exists {
		t.Error("Ключ не должен существовать после удаления")
	}
}

func TestStore_Cleanup(t *testing.T) {
	store := NewStore()

	// Устанавливаем ключи с разными TTL
	store.Set("key1", "value1", 50)
	store.Set("key2", "value2", 100)
	store.Set("key3", "value3", 0) // Без TTL

	// Ждем пока первый ключ истечет
	time.Sleep(75 * time.Millisecond)

	// Запускаем очистку
	store.Cleanup()

	// Проверяем
	if store.Exists("key1") {
		t.Error("key1 должен быть удален после очистки")
	}

	if !store.Exists("key2") {
		t.Error("key2 должен все еще существовать")
	}

	if !store.Exists("key3") {
		t.Error("key3 должен существовать (без TTL)")
	}

	// Ждем пока второй ключ истечет
	time.Sleep(50 * time.Millisecond)
	store.Cleanup()

	if store.Exists("key2") {
		t.Error("key2 должен быть удален после второй очистки")
	}
}

func TestStore_ConcurrentAccess(t *testing.T) {
	store := NewStore()
	done := make(chan bool)

	// Горутина для записи
	go func() {
		for i := 0; i < 1000; i++ {
			store.Set("key", "value", 0)
		}
		done <- true
	}()

	// Горутина для чтения
	go func() {
		for i := 0; i < 1000; i++ {
			store.Get("key")
		}
		done <- true
	}()

	// Ожидаем завершения горутин
	<-done
	<-done
}

func TestStore_UpdateValue(t *testing.T) {
	store := NewStore()

	// Устанавливаем значение
	store.Set("key", "value1", 0)
	val, _ := store.Get("key")
	if val != "value1" {
		t.Errorf("Ожидалось 'value1', получено '%s'", val)
	}

	// Обновляем значение
	store.Set("key", "value2", 0)
	val, _ = store.Get("key")
	if val != "value2" {
		t.Errorf("Ожидалось 'value2', получено '%s'", val)
	}
}

func TestStore_ExpirationImmediately(t *testing.T) {
	store := NewStore()

	// Устанавливаем ключ с прошедшим TTL (отрицательное значение)
	store.Set("key", "value", -100)

	// Ключ не должен существовать
	_, exists := store.Get("key")
	if exists {
		t.Error("Ключ с отрицательным TTL не должен существовать")
	}
}
