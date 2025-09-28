# Astra Practice

Инструмент для анализа SARIF файлов и поиска исправлений в истории версий GitHub репозиториев.

## Описание

Проект анализирует SARIF файлы с результатами статического анализа кода, извлекает контекст исходного кода из GitHub и ищет потенциальные исправления в истории коммитов.

## Функциональность

1. **Парсинг SARIF файлов** - извлечение информации о найденных проблемах
2. **Получение контекста кода** - загрузка исходного кода из GitHub
3. **Поиск исправлений** - анализ истории коммитов для поиска решений

## Требования

- Go 1.19+
- GitHub Personal Access Token
- База данных (PostgreSQL)

## Установка

1. Клонируйте репозиторий:
```bash
git clone git@github.com:SovesT1337/astra_practice.git
cd astra_practice
```

2. Установите зависимости:
```bash
go mod download
```

3. Создайте файл `.env`:
```env
GITHUB_TOKEN=your_github_token
DATABASE_URL=postgres://user:password@localhost/dbname
```

## Использование

```bash
go run main.go
```

## Структура проекта

- `main.go` - основная логика приложения
- `internal/` - внутренние модули:
  - `csvreader/` - чтение CSV файлов
  - `database/` - работа с базой данных
  - `mygitutil/` - утилиты для работы с Git
  - `sarifparser/` - парсинг SARIF файлов
- `pkg/search/` - поиск исправлений
- `schemas/` - схемы данных

## Лицензия

MIT
