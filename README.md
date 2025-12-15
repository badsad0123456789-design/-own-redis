Own-Redis

Упрощенная реализация Redis-подобного key-value хранилища на Go с использованием UDP протокола.
📋 Описание

Own-Redis - это учебный проект, реализующий базовые функции key-value базы данных в оперативной памяти. Проект демонстрирует работу с сетевыми протоколами, многопоточным программированием и принципами построения баз данных.
✨ Возможности

    ✅ Поддержка основных команд Redis: PING, SET, GET

    ✅ Работа по UDP протоколу (каждый запрос/ответ - отдельный пакет)

    ✅ Поддержка TTL (время жизни ключей)

    ✅ Потокобезопасное хранение данных

    ✅ Case-insensitive команды (PING, ping, Ping - одинаковы)

    ✅ Автоматическая очистка истекших ключей

    ✅ Graceful shutdown (обработка Ctrl+C)

🛠 Установка и сборка
Требования

    Go 1.16 или выше

    Netcat (для тестирования)

Сборка
bash

# Клонирование репозитория (если есть)
git clone <repository-url>
cd own-redis

# Или создание с нуля
mkdir own-redis
cd own-redis
go mod init own-redis

# Создание структуры проекта
mkdir -p cmd internal/store internal/server

# Создание файлов (код из раздела "Структура проекта")
# ...

# Сборка
go build -o own-redis ./cmd

# Альтернативная сборка
go build -o own-redis .

🚀 Использование
Запуск сервера
bash

# Запуск с портом по умолчанию (8080)
./own-redis

# Запуск с указанием порта
./own-redis --port 9090

# Показать справку
./own-redis --help

Пример вывода справки
text

Own Redis

Usage:
  own-redis [--port <N>]
  own-redis --help

Options:
  --help       Show this screen.
  --port N     Port number.

📡 Работа с клиентом
Использование netcat
bash

# Проверка доступности сервера
echo "PING" | nc -u 0.0.0.0 8080

# Сохранение значения
echo "SET username john_doe" | nc -u 0.0.0.0 8080

# Сохранение с TTL (10 секунд)
echo "SET session_token abc123 PX 10000" | nc -u 0.0.0.0 8080

# Получение значения
echo "GET username" | nc -u 0.0.0.0 8080

# Получение несуществующего ключа
echo "GET nonexistent" | nc -u 0.0.0.0 8080

Пример сессии
bash

# Терминал 1: Сервер
$ ./own-redis --port 8080
Server listening on UDP port 8080
Waiting for commands...

# Терминал 2: Клиент
$ nc -u localhost 8080
> PING
PONG
> SET counter 1
OK
> GET counter
1
> SET counter 2
OK
> GET counter
2
> SET temp_data "test value" PX 5000
OK
> GET temp_data
test value
# (ждем 6 секунд)
> GET temp_data
(nil)

📚 Команды
PING

Проверяет доступность сервера.
bash

PING        # → PONG
PING hello  # → hello

SET

Сохраняет значение по ключу.
bash

SET key value                    # Без срока действия
SET key value PX milliseconds    # С TTL в миллисекундах
SET firstname "John Doe"         # Сохранение строки с пробелами

GET

Получает значение по ключу.
bash

GET existing_key    # → value
GET missing_key     # → (nil)

⚙️ TTL (Time To Live)

Ключи могут иметь ограниченное время жизни:
bash

# Ключ будет автоматически удален через 5 секунд
SET temporary_data "some value" PX 5000

# В течение 5 секунд
GET temporary_data  # → "some value"

# После 5 секунд
GET temporary_data  # → (nil)

🏗 Архитектура
Структура проекта
text

own-redis/
├── cmd/
│   └── main.go                 # Точка входа, обработка аргументов
├── internal/
│   ├── store/
│   │   ├── store.go           # Потокобезопасное хранилище
│   │   └── store_test.go      # Юнит-тесты
│   └── server/
│       ├── server.go          # UDP сервер
│       └── handler.go         # Обработчик команд
├── go.mod                     # Модуль Go
└── README.md                  # Эта документация

Компоненты

    Store - потокобезопасное хранилище key-value

        Использует sync.RWMutex для конкурентного доступа

        Автоматически удаляет истекшие ключи

        Поддерживает TTL

    Server - UDP сервер

        Обрабатывает входящие запросы

        Отправляет ответы клиентам

        Управляет фоновыми процессами

    Handler - обработчик команд

        Парсит команды

        Валидирует аргументы

        Формирует ответы

🔧 Тестирование
Юнит-тесты
bash

# Запуск всех тестов
go test ./internal/store/...

# Запуск с детализированным выводом
go test -v ./internal/store/...

# Запуск тестов с покрытием
go test -cover ./internal/store/...

Интеграционное тестирование
bash

# Запуск сервера
./own-redis --port 8080

# В другом терминале - тестирование команд
./test_commands.sh

Пример тестового скрипта (test_commands.sh):
bash

#!/bin/bash
PORT=8080

test_command() {
    echo "Testing: $1"
    echo "$1" | nc -u -w1 0.0.0.0 $PORT
    echo "---"
}

test_command "PING"
test_command "SET test_key test_value"
test_command "GET test_key"
test_command "SET temp_key temp_value PX 1000"
test_command "GET temp_key"
sleep 2
test_command "GET temp_key"
test_command "GET nonexistent"

🚨 Обработка ошибок

Сервер возвращает понятные сообщения об ошибках:
text

SET key                    → (error) ERR wrong number of arguments for 'SET' command
SET key value PX           → (error) ERR syntax error
UNKNOWN_COMMAND arg1 arg2  → (error) ERR unknown command 'UNKNOWN_COMMAND'

⚡ Производительность

    Протокол: UDP (низкая задержка, нет накладных расходов на установку соединения)

    Хранение: Оперативная память (быстрый доступ O(1))

    Синхронизация: sync.RWMutex (множественное чтение, эксклюзивная запись)

    Очистка: Фоновый процесс раз в секунду

📊 Ограничения

    UDP протокол:

        Максимальный размер пакета: 65507 байт

        Нет гарантии доставки

        Нет порядка доставки пакетов

    Функциональность:

        Только 3 команды (PING, SET, GET)

        Нет persistence (данные теряются при перезапуске)

        Нет репликации

    Производительность:

        Одна горутина на запрос

        Нет пула соединений (не требуется для UDP)

🔄 Graceful Shutdown

Сервер корректно обрабатывает сигналы завершения:
bash

# Запуск сервера
./own-redis --port 8080

# Нажатие Ctrl+C в терминале сервера
^C
Received shutdown signal. Stopping server...
# Сервер корректно завершает работу

🧪 Примеры использования
Кэширование сессий
bash

# Установка сессии с TTL 30 минут
SET user:123:session "encrypted_data" PX 1800000

# Проверка сессии
GET user:123:session

Счетчики
bash

# Установка счетчика
SET page:views 0

# Обновление через клиентское приложение
# (В реальном приложении потребуется команда INCR)

Временные данные
bash

# Временный код подтверждения (5 минут)
SET confirm:email:abc123 "code_123456" PX 300000

🐛 Отладка
Включение логирования

Для отладки можно добавить логирование в код:
go

func (s *Server) handleRequest(data []byte, clientAddr *net.UDPAddr) {
    fmt.Printf("Received from %s: %s\n", clientAddr.String(), string(data))
    response := HandleCommand(string(data), s.store)
    fmt.Printf("Sending response: %s\n", response)
    // ...
}

Использование tcpdump для анализа трафика
bash

# Мониторинг UDP трафика на порту 8080
sudo tcpdump -i lo -n udp port 8080 -X

📈 Дальнейшее развитие

Возможные улучшения проекта:

    Новые команды:

        DEL - удаление ключей

        EXISTS - проверка существования

        KEYS - поиск ключей по шаблону

        INCR/DECR - атомарные операции

    Улучшения производительности:

        Пул горутин

        Более эффективная очистка истекших ключей

        Сжатие данных

    Дополнительные функции:

        Аутентификация

        Логирование операций

        Монтиторинг метрик

    Надежность:

        Persistence на диск

        Репликация

        Транзакции

🤝 Вклад в проект

    Форкните репозиторий

    Создайте ветку для новой функции

    Внесите изменения

    Напишите тесты

    Создайте Pull Request

📄 Лицензия

Этот проект создан в учебных целях. Свободное использование и модификация разрешены.
👨‍💻 Автор

Askaruly Nurislam - выпускник Alem School

    📧 Email: askaruly@hotmail.com

    🐙 GitHub: [ссылка на GitHub]

🙏 Благодарности

    Команде Redis за вдохновение

    Alem School за учебную программу

    Сообществу Go за отличную документацию