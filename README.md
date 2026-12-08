# Analytics Auth Service

Микросервис аутентификации и авторизации на Go с использованием Fiber, Ent, PostgreSQL, gqlgen и OAuth2. Пароли и секреты приложений хранятся в виде хэшей. JWT access-токены подписываются алгоритмом RS256.

## Функциональность

- регистрация пользователей через GraphQL;
- регистрация приложений с выдачей `client_id` и `client_secret`;
- получение и обновление OAuth2-токенов;
- GraphQL-операции `me`, обновление данных и пароля пользователя, архивирование пользователя;
- автоматическое применение миграций Ent при запуске;
- периодическое удаление истёкших и архивированных токенов.

## Настройка

Создание файла `.env` на основе шаблона:

```bash
cp .env.example .env
```

Генерация RSA-ключей в корне проекта:

```bash
ssh-keygen -t rsa -f key.pem -m pkcs8 -N ""
ssh-keygen -f key.pem -y -e -m pkcs8 > key.pem.pub
chmod 600 key.pem
```

## Запуск в Docker

Запуск Docker Compose из корня проекта:

```bash
docker compose up --build
```

## Регистрация и получение токена

Регистрация пользователя:

```bash
curl -X POST http://localhost:6093/query \
  -H 'Content-Type: application/json' \
  -d '{"query":"mutation { register(input: {name: \"Valeria\", email: \"user@example.com\", password: \"change-me\"}) { id name email } }"}'
```

Регистрация приложения. Мутация доступна без токена и проверяет email и пароль владельца.

```bash
curl -X POST http://localhost:6093/query \
  -H 'Content-Type: application/json' \
  -d '{"query":"mutation { registerApp(input: {email: \"user@example.com\", password: \"change-me\", domain: \"localhost\"}) { id secret } }"}'
```

Получение access- и refresh-токенов по паролю:

```bash
curl -X POST http://localhost:6093/token \
  -u '<client_id>:<client_secret>' \
  -H 'Content-Type: application/x-www-form-urlencoded' \
  --data-urlencode 'grant_type=password' \
  --data-urlencode 'username=user@example.com' \
  --data-urlencode 'password=change-me'
```

Обновление токенов:

```bash
curl -X POST http://localhost:6093/token \
  -u '<client_id>:<client_secret>' \
  -H 'Content-Type: application/x-www-form-urlencoded' \
  --data-urlencode 'grant_type=refresh_token' \
  --data-urlencode 'refresh_token=<refresh_token>'
```

## GraphQL

- `POST /query` — GraphQL endpoint;
- `GET /playground` — GraphQL Playground.

Все запросы, кроме мутаций `register` и `registerApp`, требуют заголовок `Authorization: Bearer <access_token>`.

Пример запроса текущего пользователя:

```bash
curl -X POST http://localhost:6093/query \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <access_token>' \
  -d '{"query":"query { me { id name email role } }"}'
```

## Запуск без Docker

```bash
go build ./...
go run .
```
