# Решение задачи №1: x-description в Ogen

- значение `x-description` читается из OpenAPI-операции
- значение проходит через parser, openapi-модель и внутреннюю модель генератора
- `Operation.GoDoc()` добавляет `x-description` после стандартного `description`
- добавлен unit-тест изменения генератора
- подготовлена OpenAPI-спецификация с ресурсом Task и CRUD-методами
- добавлен сервер с хранением в `map[int64]Task`
- добавлен клиент, последовательно выполняющий CRUD
- добавлен тест CRUD-сервиса
- добавлена проверка присутствия всех `x-description` в сгенерированном коде

## Требования

- Git
- Go 1.25 или новее
- интернет для клонирования Ogen и загрузки модулей

## Подготовка итогового репозитория

```bash
chmod +x bootstrap.sh
./bootstrap.sh
```

Скрипт создаст `work/ogen`, применит патч, скопирует пример, сгенерирует код и запустит проверки

## Запуск сервера

```bash
cd work/ogen/examples/task-api
go run ./cmd/server
```

Сервер работает на `http://localhost:8080`

## Запуск клиента

В другом терминале:

```bash
cd work/ogen/examples/task-api
go run ./cmd/client
```

Клиент создаёт задачу, получает список, получает одну задачу, обновляет её и удаляет

## Повторная генерация

```bash
cd work/ogen/examples/task-api
go run github.com/ogen-go/ogen/cmd/ogen --clean --package oas --target internal/oas openapi.yaml
```

## Проверки

```bash
cd work/ogen
go test ./gen/ir

cd examples/task-api
go test ./...
./check_generated.sh
```

## Файлы

- `patches/0001-add-x-description.patch` изменяет Ogen
- `task-api/openapi.yaml` описывает Task API
- `task-api/go.mod` задаёт отдельный Go-модуль примера и подключает локальный Ogen
- `task-api/internal/service/service.go` реализует CRUD и in-memory хранилище
- `task-api/internal/service/service_test.go` проверяет CRUD
- `task-api/cmd/server/main.go` запускает HTTP-сервер
- `task-api/cmd/client/main.go` запускает CRUD-сценарий через сгенерированный клиент
- `task-api/check_generated.sh` проверяет перенос `x-description` в сгенерированный код
- `bootstrap.sh` собирает итоговый репозиторий для запуска и сдачи
- `README.md` содержит инструкцию по запуску
