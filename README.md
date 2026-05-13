# PZ13: RabbitMQ и обмен сообщениями

Студент: Анастасиади Д.Е. Группа: ПИМО-01-25

## Архитектура

- **RabbitMQ Broker**: локальный брокер в контейнере Docker, доступный на портах `5672` и `15672`.
- **Tasks Service**: HTTP-сервис на Go, принимающий POST `/v1/tasks`, создающий задачу и публикующий событие `task.created` в очередь RabbitMQ.
- **Worker**: отдельный процесс на Go, читающий сообщения из очереди `task_events`, логирующий событие и подтверждающий обработку через `ack`.
- **Persistent delivery**: очередь объявляется как durable, сообщения публикуются как persistent.
- **Prefetch**: worker настраивает QoS `prefetch=1`, чтобы получать не больше одного неподтверждённого сообщения одновременно.

## Структура проекта

```
PZ29/
├── README.md
├── README_reference.md
├── deploy/
│   └── rabbit/
│       └── docker-compose.yml
├── go.mod
├── services/
│   ├── tasks/
│   │   ├── cmd/tasks/main.go
│   │   └── internal/
│   │       ├── amqpclient/client.go
│   │       ├── httpapi/handler.go
│   │       └── publisher/publisher.go
│   └── worker/
│       └── cmd/worker/main.go
``` 

## Установка зависимостей

```powershell
go mod tidy
```

## Подготовка RabbitMQ

1. Откройте терминал и перейдите в каталог `deploy/rabbit`.
2. Запустите RabbitMQ через Docker Compose:

```powershell
cd deploy\rabbit
docker compose up -d
docker compose ps
```

![](misc/docker%20up.png)

3. Перейдите в Management UI:

- http://localhost:15672
- логин / пароль: `guest` / `guest`

![](misc/rabbin%20main.png)

## Запуск сервисов

### Запуск worker

```powershell
cd services\worker
$env:RABBIT_URL = "amqp://guest:guest@localhost:5672/"
$env:QUEUE_NAME = "task_events"
go run .\cmd\worker
```

![](misc/worker%20start.png)

### Запуск tasks сервиса

```powershell
cd services\tasks
$env:RABBIT_URL = "amqp://guest:guest@localhost:5672/"
$env:QUEUE_NAME = "task_events"
$env:SERVER_ADDR = ":8082"
go run .\cmd\tasks
```

![](misc/tasks%20start.png)

## Быстрая проверка работоспособности

### 1. Проверка здоровья сервиса

```powershell
Invoke-WebRequest -Uri http://localhost:8082/health
```
![](misc/health%20check.png)

### 2. Создание задачи и публикация события

```powershell
Invoke-RestMethod `
  -Method POST `
  -Uri "http://localhost:8082/v1/tasks" `
  -ContentType "application/json" `
  -Body '{"title":"Rabbit","description":"publish event"}'
```

![](misc/create%20task.png)
![](misc/worker%20received.png)

### 3. Проверка очереди в Management UI

- Открываем `Queues` и находим очередь `task_events`.
- Проверяем, что она имеет активного consumer.

![](misc/queues.png)
![](misc/active%20consumer.png)

## Описание реализации

- `deploy/rabbit/docker-compose.yml` запускает контейнер `rabbitmq:3-management` с маппингом портов `5672` и `15672`.
- `go.mod` содержит зависимость `github.com/rabbitmq/amqp091-go`.
- `services/tasks/cmd/tasks/main.go`:
  - читает переменные окружения `RABBIT_URL`, `QUEUE_NAME`, `SERVER_ADDR`;
  - подключается к RabbitMQ;
  - объявляет очередь `task_events` как durable;
  - запускает HTTP-сервер с маршрутами `/v1/tasks` и `/health`.
- `services/tasks/internal/amqpclient/client.go` реализует подключение к RabbitMQ и создание канала.
- `services/tasks/internal/httpapi/handler.go` реализует обработчик HTTP POST `/v1/tasks`.
- `services/tasks/internal/publisher/publisher.go` публикует JSON-сообщение `task.created` в очередь и использует `DeliveryMode: amqp.Persistent`.
- `services/worker/cmd/worker/main.go` реализует consumer:
  - подключается к RabbitMQ;
  - объявляет ту же очередь `task_events`;
  - устанавливает `ch.Qos(1, 0, false)`;
  - читает сообщения с `autoAck=false`;
  - декодирует JSON и подтверждает `Ack(false)` после успешной обработки.

## Дополнительное задание №1

Реализован отдельный worker-процесс, который запускается независимо от HTTP-сервиса tasks и читает сообщения из очереди.

## Режим публикации

Для `tasks` сервиса выбран режим **best effort**:
- задача считается созданной,
- ошибка публикации логируется,
- клиент получает успешный ответ даже при сбое отправки события.

## Контрольные вопросы

1. Зачем нужен брокер сообщений, если между сервисами можно использовать HTTP?
   - HTTP подходит для синхронных запросов, когда сервис сразу ждёт ответ.
   - Брокер сообщений нужен для асинхронной работы: один сервис публикует событие, другой обрабатывает его позже.
   - Это уменьшает зависимость сервисов друг от друга и повышает отказоустойчивость.

2. Что такое producer и consumer?
   - Producer публикует сообщения в очередь.
   - Consumer читает сообщения из очереди и обрабатывает их.
   - В этой работе `tasks` — producer, `worker` — consumer.

3. Почему сообщение нужно публиковать только после успешного создания задачи?
   - Чтобы не создавать событие для несуществующей задачи.
   - Это поддерживает согласованность: событие отражает факт успешного выполнения операции.

4. Что такое ack и зачем он нужен?
   - `ack` — подтверждение успешной обработки сообщения.
   - После `ack` брокер удаляет сообщение из очереди.
   - Если consumer не отправляет ack, сообщение может быть доставлено снова.

5. Почему возможна повторная доставка сообщения?
   - Если consumer упал или потерял соединение до ack.
   - Если сообщение осталось неподтверждённым, RabbitMQ может выдать его повторно.
   - Это важно учитывать при разработке идемпотентного обработчика.

6. Что делает параметр prefetch?
   - Ограничивает число неподтверждённых сообщений, которые брокер может отправить одному consumer.
   - С `prefetch=1` worker получает не более одного сообщения за раз.
   - Это помогает контролировать нагрузку и избегать перегрузки обработчика.

7. Чем durable queue отличается от non-durable queue?
   - `durable` очередь сохраняется при перезапуске брокера.
   - `non-durable` очередь теряется при перезапуске RabbitMQ.
   - Для надёжной доставки учебного события очередь должна быть durable.

8. Почему JSON удобен как учебный формат сообщения?
   - Он легко читается человеком.
   - В Go его просто сериализовать и десериализовать через `encoding/json`.
   - Формат согласуется с предыдущими практическими работами, где уже использовался JSON.

9. Что означает режим best effort при публикации события?
   - Ошибка публикации не критична для ответа клиенту.
   - Сервис логирует проблему, но возвращает успешный результат.
   - Такой режим прост и удобен для учебных сценариев.

10. Почему worker лучше выносить в отдельный процесс, а не смешивать с HTTP-обработчиками?
   - Отдельный worker изолирован и может масштабироваться независимо.
   - HTTP-сервис остаётся лёгким и отвечает только за API.
   - Отдельный процесс лучше управляет долгими или фоновых задачами без блокировки HTTP-потоков.
