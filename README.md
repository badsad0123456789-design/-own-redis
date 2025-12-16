# Own-Redis

Упрощенная реализация Redis-подобного **key-value хранилища на Go** с использованием **UDP протокола**.

---

## 📋 Описание

Own-Redis - это учебный проект, реализующий базовые функции key-value базы данных в оперативной памяти. Проект демонстрирует работу с сетевыми протоколами, многопоточным программированием и принципами построения баз данных.

## ✨ Возможности

* **✅ Поддержка основных команд Redis:** `PING`, `SET`, `GET`
* **✅ Работа по UDP протоколу** (каждый запрос/ответ - отдельный пакет)
* **✅ Поддержка TTL** (время жизни ключей)
* **✅ Потокобезопасное хранение данных**
* **✅ Case-insensitive команды** (`PING`, `ping`, `Ping` - одинаковы)
* **✅ Автоматическая очистка истекших ключей**
* **✅ Graceful shutdown** (обработка Ctrl+C)

## 🛠 Установка и сборка

### Требования

* Go 1.16 или выше
* Netcat (для тестирования)

### Сборка

```bash
# Клонирование репозитория (если есть)
git clone git@git.platform.alem.school:bayskak/own-redis.git
cd own-redis

# Сборка исполняемого файла
go build -o own-redis ./cmd 
# или
go build -o own-redis .
````

-----

## 🚀 Использование

### Запуск сервера

```bash
# Запуск с портом по умолчанию (8080)
./own-redis

# Запуск с указанием порта
./own-redis --port 9090

# Показать справку
./own-redis --help
```

### Пример вывода справки

```text
Own Redis

Usage:
  own-redis [--port <N>]
  own-redis --help

Options:
  --help       Show this screen.
  --port N     Port number.
```

-----

## 📡 Работа с клиентом

Используйте **netcat** в режиме UDP (`-u`) для взаимодействия с сервером.

### Использование netcat

```bash
# Проверка доступности сервера
echo "PING" | nc -u 0.0.0.0 8080   # → PONG

# Сохранение значения
echo "SET username john_doe" | nc -u 0.0.0.0 8080 # → OK

# Сохранение с TTL (10 секунд = 10000 миллисекунд)
echo "SET session_token abc123 PX 10000" | nc -u 0.0.0.0 8080 # → OK

# Получение значения
echo "GET username" | nc -u 0.0.0.0 8080 # → john_doe

# Получение несуществующего ключа
echo "GET nonexistent" | nc -u 0.0.0.0 8080 # → (nil)
```

### Пример сессии

```bash
# Терминал 1: Сервер
$ ./own-redis --port 8080
Server listening on UDP port 8080
Waiting for commands...

# Терминал 2: Клиент (запросы в netcat завершаются принудительно флагом -w1)
$ echo "PING" | nc -u -w1 localhost 8080
PONG
$ echo "SET counter 1" | nc -u -w1 localhost 8080
OK
$ echo "GET counter" | nc -u -w1 localhost 8080
1
$ echo "SET temp_data \"test value\" PX 5000" | nc -u -w1 localhost 8080
OK
$ echo "GET temp_data" | nc -u -w1 localhost 8080
test value
# (ждем 6 секунд)
$ echo "GET temp_data" | nc -u -w1 localhost 8080
(nil)
```

-----

## 📚 Команды

### `PING`

Проверяет доступность сервера.

```bash
PING        # → PONG
PING hello  # → hello
```

### `SET`

Сохраняет значение по ключу. Опционально `PX` устанавливает время жизни в миллисекундах.

```bash
SET key value                    # Без срока действия
SET key value PX milliseconds    # С TTL в миллисекундах
SET firstname "John Doe"         # Сохранение строки с пробелами
```

### `GET`

Получает значение по ключу.

```bash
GET existing_key    # → value
GET missing_key     # → (nil)
```

## ⚙️ TTL (Time To Live)

Ключи могут иметь ограниченное время жизни, после которого они автоматически удаляются.

```bash
# Ключ будет автоматически удален через 5 секунд (5000 мс)
SET temporary_data "some value" PX 5000

# В течение 5 секунд
GET temporary_data  # → "some value"

# После 5 секунд
GET temporary_data  # → (nil)
```

-----

## 🏗 Архитектура

### Структура проекта

```text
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
```

### Компоненты

  * **Store** - Потокобезопасное хранилище key-value.
      * Использует `sync.RWMutex` для конкурентного доступа.
      * Автоматически удаляет истекшие ключи в фоновом режиме.
  * **Server** - UDP сервер.
      * Обрабатывает входящие запросы.
      * Отправляет ответы клиентам.
  * **Handler** - Обработчик команд.
      * Парсит команды и валидирует аргументы.
      * Взаимодействует со **Store** и формирует ответы.

-----

## 🔧 Тестирование

### Юнит-тесты

```bash
# Запуск всех тестов в пакете store
go test ./internal/store/...

# Запуск с детализированным выводом
go test -v ./internal/store/...

# Запуск тестов с покрытием
go test -cover ./internal/store/...
```

### Интеграционное тестирование

Можно использовать тестовый скрипт, взаимодействующий с запущенным сервером через `netcat`.

```bash
# 1. Запуск сервера в одном терминале
./own-redis --port 8080

# 2. В другом терминале - запуск тестового скрипта
./test_commands.sh
```

-----

## 🚨 Обработка ошибок

Сервер возвращает понятные сообщения об ошибках в формате Redis.

```text
SET key                    → (error) ERR wrong number of arguments for 'SET' command
SET key value PX           → (error) ERR syntax error
UNKNOWN_COMMAND arg1 arg2  → (error) ERR unknown command 'UNKNOWN_COMMAND'
```

## 📊 Ограничения

  * **UDP протокол:**
      * Нет гарантии и порядка доставки пакетов.
      * Ограничение на максимальный размер пакета (65507 байт).
  * **Функциональность:**
      * Только 3 команды (`PING`, `SET`, `GET`).
      * **Нет persistence** (данные хранятся только в оперативной памяти).
      * Нет репликации или транзакций.

-----

## 📈 Дальнейшее развитие

Возможные улучшения проекта:

  * **Новые команды:** `DEL`, `EXISTS`, `KEYS`, `INCR`/`DECR`.
  * **Надежность:** Реализация **Persistence** (сохранение на диск).
  * **Производительность:** Пул горутин, более эффективная очистка.

## 🤝 Вклад в проект

1.  Форкните репозиторий.
2.  Создайте новую ветку (`git checkout -b feature/awesome-feature`).
3.  Внесите изменения и напишите тесты.
4.  Создайте **Pull Request**.

## 🙏 Благодарности

  * Команде **Redis** за вдохновение.
  * **Alem School** за учебную программу.