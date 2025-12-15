package main

import (
	"flag"
	"fmt"
	"os"
	"own-redis/internal/server"
)

// printUsage печатает информацию об использовании программы
func printUsage() {
	fmt.Println("Own Redis")
	fmt.Println()
	fmt.Println("Использование:")
	fmt.Println("  own-redis [--port <N>]")
	fmt.Println("  own-redis --help")
	fmt.Println()
	fmt.Println("Опции:")
	fmt.Println("  --help       Показать эту справку.")
	fmt.Println("  --port N     Номер порта.")
}

func main() {
	var port int
	var help bool

	flag.IntVar(&port, "port", 8080, "Номер порта")
	flag.BoolVar(&help, "help", false, "Показать справку")
	flag.Parse()

	if help {
		printUsage()
		os.Exit(0)
	}

	// Создаем и запускаем сервер
	srv := server.NewServer(port)
	if err := srv.Start(); err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
		os.Exit(1)
	}
}
