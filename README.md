### AggregationOfSubscriptions

AggregationOfSubscriptions - это приложение  для агрегации и управления данныых об онлайн-подписках. Приложение имеет полный CRUD, а также возможность подсчета стоимости подписок за определенный период.

##### Локальный запуск
Сначала требуется скачать файл из репзитория.
```shell
git clone https://github.com/Dens-CPU/AggregationOfSubscriptions.git
```

После скачивания проекта требуется обновить все зависимости.
```shell
go mod tidy
```

В файле конфигурации `.env` требуется указать адрес для подключения к PostgreSQL в строке с переменной окружения `DB_DSN`. Так же стоит убедиться, что в PostgreSQL создана база данных `OnlineSubs`
```env
DB_DSN=postgres://postgres:password@ip_adress:5432/OnlineSubs
```

Далее с помощью миграций нужно создать таблицы в БД.
```shell
goose -dir /migrations postgres "postgres://postgres:12345@127.0.0.1:5432/OnlineSubs" up 
```
Отменить миграция можно с помощью команды
```shell
goose -dir /migrations postgres "postgres://postgres:12345@127.0.0.1:5432/OnlineSubs" down
```
Таблицы будут удалены из БД

Теперь можно запустить приложение из корня проекта.
```shell
go run cmd/server.go
```
Сервер будет запущен на порту `8080`.

Для доступа к swagger-документации нужно обратиться по адресу:
```
http://localhost:8080/swagger/index.html
```
Swagger позволяет просматривать все эндпоинты и тестировать их.

##### Запуск с помощью Docker
Для запуска сервиса в Docker-compose требуется установить docker.

После скачивания, обновления зависимостей и редактирования файла `.env` требуется запустить контейнер
```shell
 docker-compose up --build
```
Приложение будет запущено в контейнере на порту `8080`.