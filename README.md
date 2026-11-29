# shortener

Небольшой сервис сокращения ссылок на Go (только стандартная библиотека).
Хранилище — в памяти процесса, пользователи различаются по подписанной cookie.

[![CI](../../actions/workflows/ci.yml/badge.svg)](../../actions/workflows/ci.yml)

## Быстрый старт

Нужен Go 1.22+.

```bash
go run ./cmd/shortener
# или
make run
```

Через Docker:

```bash
docker build -t shortener .
docker run --rm -p 8080:8080 -e SECRET_KEY=change-me shortener
```

## Настройка

| Переменная   | По умолчанию            | Описание                                      |
|--------------|-------------------------|-----------------------------------------------|
| `ADDR`       | `:8080`                 | Адрес, который слушает сервер                 |
| `BASE_URL`   | `http://localhost:8080` | Префикс коротких ссылок в ответах             |
| `SECRET_KEY` | значение для разработки | Ключ подписи cookie. **В продакшене задайте свой** |

## API

| Метод и путь          | Описание                                   | Ответы                              |
|-----------------------|--------------------------------------------|-------------------------------------|
| `POST /api/shorten`   | Тело `{"url": "https://..."}`              | `201` `{"result": "<короткая ссылка>"}`, `400` |
| `GET /{id}`           | Редирект на оригинальный URL               | `307`, `404`                        |
| `GET /api/user/urls`  | Ссылки текущего пользователя               | `200` список, `204` пусто, `401` cookie без ID |

Пример:

```bash
curl -i -c cookies.txt -X POST localhost:8080/api/shorten \
  -d '{"url":"https://example.com/very/long/path"}'

curl -i -b cookies.txt localhost:8080/api/user/urls
```

## Тесты

```bash
make test   # go test -race -cover ./...
```

## Структура

```
cmd/shortener/        точка входа
internal/app/         HTTP-хендлеры
internal/auth/        подписанные cookie (HMAC-SHA256)
internal/storage/     хранилище в памяти
```

## Ограничения

Данные хранятся в памяти и пропадают при перезапуске. При смене `SECRET_KEY`
ранее выданные cookie перестают проходить проверку — пользователи получат новые.
""         # �� ������ �ࠢ��, ���ਬ�� ��ப� � README
