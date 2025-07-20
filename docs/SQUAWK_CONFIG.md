# Squawk Configuration Guide

Этот проект использует [Squawk](https://github.com/sbdchd/squawk) для линтинга SQL миграций. Конфигурация разделена на несколько профилей для разных сценариев использования.

## Файлы конфигурации

### `.squawk.toml` (основная конфигурация)

Стандартная конфигурация для ежедневной разработки. Включает разумные правила безопасности с некоторыми исключениями для удобства разработки.

**Использование:**

```bash
make lint-migrations
```

### `.squawk.strict.toml` (строгая конфигурация)

Строгие правила для production-развертываний. Включает все проверки безопасности и производительности.

**Использование:**

```bash
make lint-migrations-strict
```

### `test-squawk2.toml` и `test-squawk3.toml` (тестовые конфигурации)

Более мягкие правила для тестирования и экспериментов.

**Использование:**

```bash
make lint-migrations-test CONFIG=test-squawk2.toml
make lint-migrations-test CONFIG=test-squawk3.toml FILES=./migrations/specific_file.sql
```

## Доступные команды Make

| Команда | Описание |
|---------|----------|
| `make lint` | Запуск всех линтеров (включая стандартные правила SQL) |
| `make lint-strict` | Запуск всех линтеров со строгими правилами SQL |
| `make lint-migrations` | Запуск только SQL линтера с основными правилами |
| `make lint-migrations-strict` | Запуск только SQL линтера со строгими правилами |
| `make lint-migrations-test` | Запуск SQL линтера с тестовой конфигурацией |

## Основные правила Squawk

### Исключенные правила (в стандартной конфигурации)

- `ban-drop-table` - разрешает DROP TABLE операции
- `ban-drop-column` - разрешает DROP COLUMN операции  
- `require-concurrent-index-creation` - разрешает создание индексов без CONCURRENTLY
- `prefer-text-field` - разрешает использование VARCHAR полей

### Включенные правила

- `adding-field-with-default` - предупреждает о добавлении полей с дефолтными значениями
- `adding-not-nullable-field` - предупреждает о добавлении NOT NULL полей без дефолтов
- `changing-column-type` - предупреждает об изменении типов колонок
- `renaming-column` - предупреждает о переименовании колонок
- `renaming-table` - предупреждает о переименовании таблиц
- `adding-primary-key-constraint` - предупреждает о добавлении первичных ключей
- `adding-foreign-key-constraint` - предупреждает о добавлении внешних ключей
- `adding-unique-constraint` - предупреждает о добавлении уникальных ограничений

## Рекомендации по использованию

### Для разработки

Используйте стандартную конфигурацию:

```bash
make lint-migrations
```

### Перед отправкой в production

Используйте строгую конфигурацию:

```bash
make lint-migrations-strict
```

### Для экспериментов

Используйте тестовые конфигурации:

```bash
make lint-migrations-test CONFIG=test-squawk3.toml
```

### Для проверки конкретных файлов

```bash
make lint-migrations-test CONFIG=test-squawk2.toml FILES=./migrations/20241126184232_create_contracts_table.sql
```

## Настройка CI/CD

В pipeline рекомендуется использовать строгую конфигурацию для production-веток:

```yaml
# Пример для GitHub Actions
- name: Lint SQL migrations (strict)
  run: make lint-migrations-strict
```

## Кастомизация правил

Для добавления или исключения правил отредактируйте соответствующий `.toml` файл:

```toml
# Добавить исключение
exclude = [
    "ban-drop-table",
    "your-new-exclusion",
]

# Добавить правило
include = [
    "adding-field-with-default", 
    "your-new-rule",
]
```

Полный список доступных правил см. в [документации Squawk](https://github.com/sbdchd/squawk#rules).
