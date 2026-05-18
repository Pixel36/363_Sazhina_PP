# Библиотека - API для учёта книг

## Запуск

```powershell
go mod tidy
go run main.go
```

Сервер: `http://localhost:8080`

## Эндпоинты

| Метод | URL | Описание |
|-------|-----|----------|
| POST | `/books` | добавить книгу |
| GET | `/books` | список книг (пагинация, фильтр) |
| GET | `/books/{id}` | книга по ID |
| PUT | `/books/{id}` | обновить книгу |
| POST | `/users` | регистрация читателя |
| GET | `/users/{id}/books` | книги на руках у читателя |
| POST | `/issues` | выдать книгу |
| POST | `/returns` | вернуть книгу |

## Как выполнять запросы

- **Для отправки данных (POST, PUT)** - используйте PowerShell.  
- **Для чтения данных (GET)** - используйте `curl.exe`.  
  `curl.exe` встроен в Windows, работает в PowerShell или через `Win+R → cmd`.

## Примеры запросов

### 1. Добавить книгу (PowerShell)
```powershell
$body = @{
    title = "Война и мир"
    author = "Лев Толстой"
    isbn = "978-5-17-118919-8"
    year = 1869
} | ConvertTo-Json
$bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
Invoke-RestMethod -Uri "http://localhost:8080/books" -Method Post -Body $bytes -ContentType "application/json; charset=utf-8"
```

### 2. Список всех книг (curl.exe)
```powershell
curl.exe http://localhost:8080/books
```

### 3. Пагинация (страница 2, 5 книг) (curl.exe)
```powershell
curl.exe "http://localhost:8080/books?limit=5&offset=5"
```

### 4. Фильтр по автору (curl.exe)
```powershell
curl.exe "http://localhost:8080/books?author=Лев%20Толстой"
```

### 5. Фильтр по статусу (Available) (curl.exe)
```powershell
curl.exe "http://localhost:8080/books?status=Available"
```

### 6. Получить книгу по ID (curl.exe)
```powershell
curl.exe http://localhost:8080/books/df7e74fb-7d80-4616-9cc8-69cab67249ee
```

### 7. Обновить книгу (PowerShell)
```powershell
$body = @{ title = "Война и мир. Том 1" } | ConvertTo-Json
$bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
Invoke-RestMethod -Uri "http://localhost:8080/books/df7e74fb-7d80-4616-9cc8-69cab67249ee" -Method Put -Body $bytes -ContentType "application/json; charset=utf-8"
```

### 8. Зарегистрировать читателя (PowerShell)
```powershell
$body = @{
    name = "Иван Петров"
    email = "ivan@example.com"
} | ConvertTo-Json
$bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
Invoke-RestMethod -Uri "http://localhost:8080/users" -Method Post -Body $bytes -ContentType "application/json; charset=utf-8"
```

### 9. Получить книги читателя (curl.exe)
```powershell
curl.exe http://localhost:8080/users/f3cd7505-28ae-47a3-b2ad-c657f48942ec/books
```

### 10. Выдать книгу (PowerShell)
```powershell
$body = @{
    book_id = "df7e74fb-7d80-4616-9cc8-69cab67249ee"
    user_id = "f3cd7505-28ae-47a3-b2ad-c657f48942ec"
} | ConvertTo-Json
$bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
Invoke-RestMethod -Uri "http://localhost:8080/issues" -Method Post -Body $bytes -ContentType "application/json; charset=utf-8"
```

### 11. Вернуть книгу (PowerShell)
```powershell
$body = @{
    book_id = "df7e74fb-7d80-4616-9cc8-69cab67249ee"
    user_id = "f3cd7505-28ae-47a3-b2ad-c657f48942ec"
} | ConvertTo-Json
$bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
Invoke-RestMethod -Uri "http://localhost:8080/returns" -Method Post -Body $bytes -ContentType "application/json; charset=utf-8"
```

## Коды ответов

- `201 Created` - объект создан
- `204 No Content` - успех (выдача/возврат)
- `400 Bad Request` - неверные данные
- `404 Not Found` - не найдено
- `500 Internal Server Error` - ошибка сервера

## Примечание

- При отправке через PowerShell ответы на `POST`/`PUT` могут отображать кракозябры - это особенность вывода PowerShell, сами данные в базу попадают корректно.
- Для просмотра данных (GET) всегда используйте `curl.exe` - он показывает русские буквы нормально.
- Замените `UUID_КНИГИ` и `UUID_ЧИТАТЕЛЯ` на реальные идентификаторы из ответов сервера.
