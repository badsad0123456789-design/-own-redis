package server

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"own-redis/internal/store"
	"syscall"
	"time"
)

// Server представляет UDP сервер key-value хранилища
type Server struct {
	port  int          // Порт сервера
	store *store.Store // Хранилище данных
	stop  chan bool    // Канал для остановки горутин
	conn  *net.UDPConn // UDP соединение
}

// NewServer создает новый сервер
func NewServer(port int) *Server {
	return &Server{
		port:  port,
		store: store.NewStore(),
		stop:  make(chan bool),
	}
}

// Start запускает сервер
func (s *Server) Start() error {
	// Запускаем воркер для очистки истекших ключей
	go s.cleanupWorker()

	// Создаем UDP адрес
	addr := fmt.Sprintf("0.0.0.0:%d", s.port)
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return fmt.Errorf("ошибка разрешения адреса: %w", err)
	}

	// Слушаем UDP соединение
	s.conn, err = net.ListenUDP("udp", udpAddr)
	if err != nil {
		return fmt.Errorf("ошибка прослушивания UDP: %w", err)
	}
	defer s.conn.Close()

	fmt.Printf("Сервер запущен на UDP порту %d\n", s.port)
	fmt.Println("Ожидание команд...")

	// Обработка сигналов завершения
	go s.handleSignals()

	// Основной цикл обработки запросов
	return s.handleRequests()
}

// handleRequests обрабатывает входящие UDP запросы
func (s *Server) handleRequests() error {
	buffer := make([]byte, 65507) // Максимальный размер UDP пакета

	for {
		select {
		case <-s.stop:
			return nil
		default:
			// Устанавливаем таймаут для возможности проверки stop канала
			s.conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))

			n, clientAddr, err := s.conn.ReadFromUDP(buffer)
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				return fmt.Errorf("ошибка чтения из UDP: %w", err)
			}

			// Обрабатываем запрос в горутине для конкурентности
			go s.handleRequest(buffer[:n], clientAddr)
		}
	}
}

// handleRequest обрабатывает один запрос
func (s *Server) handleRequest(data []byte, clientAddr *net.UDPAddr) {
	response := HandleCommand(string(data), s.store)

	if response != "" {
		_, err := s.conn.WriteToUDP([]byte(response+"\n"), clientAddr)
		if err != nil {
			fmt.Printf("Ошибка отправки ответа: %v\n", err)
		}
	}
}

// cleanupWorker периодически очищает истекшие ключи
func (s *Server) cleanupWorker() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.store.Cleanup()
		case <-s.stop:
			return
		}
	}
}

// handleSignals обрабатывает сигналы ОС для graceful shutdown
func (s *Server) handleSignals() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	fmt.Println("\nПолучен сигнал завершения. Останавливаем сервер...")
	s.Stop()
}

// Stop останавливает сервер
func (s *Server) Stop() {
	close(s.stop)
	if s.conn != nil {
		s.conn.Close()
	}
}
