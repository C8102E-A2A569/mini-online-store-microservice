# Mini Online Store Microservice

> **Проект с микросервисной архитектурой интернет-магазина на Go** 

# Содержание

- [Технологии](#the-goals-of-this-project)
- [Сервисы](#plan)
- [Запуск](#how-to-run)
    - [Docker-Compose](#docker-compose)
    - [Build](#build)
    - [Run](#run)
    - [Test](#test)
- [Документация API](#documentation-apis)

## Технологии

- `Rabbitmq` - асинхронная коммуникация между микросервисами.
- `gRPC` для внутреннего взаимодействия микросервисов.
- `CQRS` реализация с использованием библиотеки `mehdihadeli/Go-MediatR`.
- `Postgres` в качестве базы данных с использованием библиотеки `go-gorm/gorm`.
- `go-playground/validator` для валидации входных данных REST-запросов.
- `OpenTelemetry` для распределённого трассирования на базе Jaeger.
- `OAuth2` для реализации аутентификации и авторизации.
- `Echo Framework` для RESTful API.
- `Swagger` с `swaggo/swag` для генерации документации API.
- `uber-go/fx` для внедрения зависимостей.
- `Viper` для управления конфигурациями.
- `logrus` для логирования.
- `Unit Testing`, `Integration Testing` и `End-to-End Testing` на уровне тестирования.
- `Docker-Compose` для деплоя.

## Микросервисы
- `/identity_service` - аутентификация и авторизация
- `/inventory_service` - управление товарами и каталогом
- `/product_service` - учёт складских остатков / связь товара с количеством на складе

## Запуск

> ### Docker-Compose
В корне проекта выполнить команду: 
```bash
docker-compose -f ./deployments/docker-compose/infrastructure.yaml up -d
```

> ### Build
В каждом микросервисе выполнить команду:
```bash
go build -v ./...
```

> ### Run
В каждом микросервисе выполнить команду: 
```bash
go run -v ./...
```

> ### Test
В каждом микросервисе выполнить команду:
```bash
go test -v ./...
```

> ### Документация API

У каждого микросервиса есть `Swagger OpenAPI`. Перейдите на `/swagger/index.html`, чтобы увидеть все эндпоинты: 

> Для генерации Swagger API нужно выполнить команду ниже:
```bash
go install github.com/swaggo/swag/cmd/swag@v1.8.3
```

