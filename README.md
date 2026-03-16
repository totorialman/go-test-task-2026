# go-test-task-2026
Старался придерживаться чистой архитектуры, в gw-currency-wallet 3 уровня:  
handler -> service -> storage  
у каждого слоя есть свои модели и соответсвенно конверторы. 

У gw-exchanger только 2 слоя - мне кажется, что уровень бизнес логики тут лишний.  
Ошибки вынес в общий пакет.  
Для миграций использовал goose.  

Коллекция постман лежит в ./gw-currency-wallet/docs/go-test-task-2026.postman_collection.json
## Запуск

### 1. Запуск всех сервисов

```bash
# Запустит все сервисы + применит миграции
make up
```

---

## Тесты

### Unit-тесты 

```bash
make test-unit
```

### Интеграционные тесты 

```bash
make test-integration
```
---

## Порты
#### gw-currency-wallet - 8080
#### gw-exchanger - 50051

## Проверка данных в MongoDB
```bash
docker exec mongodb mongosh notifications --eval \
  "db.large_transfers.find().sort({timestamp: -1}).limit(5).pretty()"
```
  ![alt text](image.png)