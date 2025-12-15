package server

import (
	"fmt"
	"own-redis/internal/store"
	"strings"
)

// parseCommand парсит строку команды и аргументы
func parseCommand(input string) (string, []string) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return "", nil
	}

	command := strings.ToUpper(parts[0])
	args := parts[1:]
	return command, args
}

// HandleCommand обрабатывает команду и возвращает ответ
func HandleCommand(input string, store *store.Store) string {
	command, args := parseCommand(input)

	if command == "" {
		return ""
	}

	switch command {
	case "PING":
		return handlePING(args)
	case "SET":
		return handleSET(args, store)
	case "GET":
		return handleGET(args, store)
	default:
		return fmt.Sprintf("(error) ERR unknown command '%s'", command)
	}
}

// handlePING обрабатывает команду PING
func handlePING(args []string) string {
	if len(args) > 0 {
		return strings.Join(args, " ")
	}
	return "PONG"
}

// handleSET обрабатывает команду SET
func handleSET(args []string, store *store.Store) string {
	if len(args) < 2 {
		return "(error) ERR wrong number of arguments for 'SET' command"
	}

	key := args[0]
	value := args[1]
	ttl := 0

	// Парсим опции
	for i := 2; i < len(args); i++ {
		arg := strings.ToUpper(args[i])

		switch arg {
		case "PX":
			if i+1 >= len(args) {
				return "(error) ERR syntax error"
			}

			ttlStr := args[i+1]
			var ttlVal int
			n, err := fmt.Sscanf(ttlStr, "%d", &ttlVal)
			if err != nil || n != 1 || ttlVal <= 0 {
				return "(error) ERR syntax error"
			}
			ttl = ttlVal
			i++ // Пропускаем значение PX
		default:
			// Если это не опция, это часть значения
			value = strings.Join(args[1:i+1], " ")
		}
	}

	store.Set(key, value, ttl)
	return "OK"
}

// handleGET обрабатывает команду GET
func handleGET(args []string, store *store.Store) string {
	if len(args) < 1 {
		return "(error) ERR wrong number of arguments for 'GET' command"
	}

	key := args[0]
	value, exists := store.Get(key)
	if !exists {
		return "(nil)"
	}
	return value
}
