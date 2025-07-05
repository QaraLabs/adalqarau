# Telegram Service

The Telegram Service provides real-time user notifications and secure account linking functionality through Telegram Bot API integration. This service enables users to connect their Telegram accounts to receive notifications about exports, system events, and other important updates.

## Overview

The Telegram Service offers:

- **Account Linking**: Secure connection between DACA user accounts and Telegram profiles
- **Real-time Notifications**: Automated alerts for export status, system events, and user actions
- **Secure Code Generation**: Temporary 6-digit codes with automatic expiration
- **Multi-language Support**: Bot interface in Russian for the target audience
- **Background Processing**: Standalone bot service with polling and message handling

## API Reference

### gRPC Service Definition

```protobuf
syntax = "proto3";

package telegram.v1;

import "google/api/annotations.proto";
import "google/api/field_behavior.proto";

service TelegramService {
  // Connect links a Telegram user to a DACA user account using a code.
  rpc Connect (ConnectRequest) returns (ConnectResponse) {
    option (google.api.http) = {
      post: "/v1/telegram/auth/connect"
      body: "*"
    };
  }
}

message ConnectRequest {
  string code = 1 [(google.api.field_behavior) = REQUIRED];
}

message ConnectResponse {
  bool success = 1 [(google.api.field_behavior) = REQUIRED];
  string message = 2 [(google.api.field_behavior) = REQUIRED];
}
```

### REST API

#### Connect Telegram Account

**Endpoint:** `POST /v1/telegram/auth/connect`

**Description:** Links a Telegram account to a DACA user using a temporary connect code.

**Request Body:**
```json
{
  "code": "123456"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Telegram account successfully linked"
}
```

**Response Codes:**
- `200 OK` - Account successfully linked
- `400 Bad Request` - Invalid or expired code
- `404 Not Found` - User not found
- `500 Internal Server Error` - Server error

## Architecture

### Service Components

1. **Telegram Bot Service** (`cmd/cronjobs/telegram_bot/`)
   - Standalone polling service
   - Handles incoming messages and commands
   - Manages user interactions

2. **Telegram Adapter** (`internal/adapter/telegram/`)
   - Telegram API client wrapper
   - Message sending functionality
   - Error handling and retry logic

3. **Service Layer** (`internal/service/telegram/`)
   - Business logic implementation
   - Connect code management
   - User notification handling

4. **Application Layer** (`internal/app/telegram/`)
   - gRPC service implementation
   - Request validation
   - Response formatting

### Data Flow

```
User → Telegram Bot → Bot Service → Telegram Service → Vault Storage
                                                    → Database Updates
                                                    → User Notifications
```

## Features

### Account Linking

#### Process Flow

1. **User Initiation**
   - User starts conversation with bot using `/start`
   - Bot provides welcome message and instructions

2. **Code Request**
   - User sends `/connect` command
   - Bot generates secure 6-digit code
   - Code stored in Vault with 5-minute TTL

3. **Account Connection**
   - User enters code in DACA web interface
   - System validates code and links accounts
   - Confirmation sent via Telegram

4. **Future Notifications**
   - Linked users receive automated notifications
   - Export status updates, system alerts, etc.

#### Security Features

- **Temporary Codes**: 6-digit codes with 5-minute expiration
- **Unique Generation**: Cryptographically secure random codes
- **Single Use**: Codes are consumed after successful linking
- **Vault Storage**: Secure storage with automatic cleanup
- **User Verification**: Links only to authenticated DACA users

### Bot Commands

#### `/start`
Welcome message and bot introduction.

**Response:**
```
Добро пожаловать в DACA Bot!

Этот бот поможет вам получать уведомления о выгрузках данных.

Доступные команды:
/connect - Подключить ваш Telegram к аккаунту DACA
/help - Показать справку
```

#### `/connect`
Generate a temporary code for account linking.

**Response:**
```
Ваш код для подключения: 123456

Этот код действителен в течение 5 минут.

Чтобы подключить свой аккаунт DACA:
1. Войдите в систему DACA
2. Перейдите в настройки профиля
3. Введите этот код в поле 'Код подключения Telegram'

Если вы введете /connect повторно, предыдущий код будет отменен.
```

#### `/help`
Display available commands and usage instructions.

**Response:**
```
DACA Bot - Справка

Доступные команды:
/start - Начать работу с ботом
/connect - Получить код для подключения к аккаунту DACA
/help - Показать эту справку

После подключения вы будете получать уведомления о:
- Начале обработки выгрузок
- Завершении выгрузок
- Ошибках при обработке
```

### Notification System

#### Notification Types

1. **Export Notifications**
   - Processing started
   - Completion with download link
   - Failure with error details

2. **System Notifications**
   - Account linking confirmations
   - Security alerts
   - Maintenance updates

#### Message Templates

**Export Started:**
```
🚀 Обработка экспорта начата
📄 Тип: {export_type}
⏰ Время: {timestamp}
```

**Export Completed:**
```
✅ Экспорт завершен успешно
📁 Файл готов к скачиванию
🔗 Ссылка: {download_url}
⏰ Время завершения: {timestamp}
```

**Export Failed:**
```
❌ Ошибка при обработке экспорта
📋 Детали: {error_message}
🔄 Попробуйте позже или обратитесь в поддержку
⏰ Время ошибки: {timestamp}
```

**Account Linked:**
```
🔗 Аккаунт успешно подключен!
✅ Теперь вы будете получать уведомления о выгрузках
👤 Пользователь: {username}
```

## Configuration

### Service Configuration

```yaml
telegram:
  token: "YOUR_BOT_TOKEN"     # Bot token from BotFather
  chat_id: 123456789          # Default chat for system notifications
```

### Environment Variables

```bash
# Development
export TELEGRAM_BOT_TOKEN="your_bot_token"
export TELEGRAM_CHAT_ID="your_chat_id"

# Production - use secrets management
TELEGRAM_BOT_TOKEN="${VAULT_SECRET}"
```

### Vault Configuration

```yaml
vault:
  address: "http://vault:8200"
  token: "vault-token"
```

## Implementation Details

### Connect Code Storage

```go
type ConnectCode struct {
    Code       string    `json:"code"`
    TelegramID int64     `json:"telegram_id"`
    ExpiresAt  time.Time `json:"expires_at"`
}

// Storage patterns
codeKey := fmt.Sprintf("telegram_code_%s", code)
userKey := fmt.Sprintf("telegram_user_%d", telegramID)

// Store with 5-minute TTL
err := vaultClient.StoreWithTTL(ctx, codeKey, connectCode, 5*time.Minute)
```

### Database Schema

```sql
-- User table extension
ALTER TABLE users 
ADD COLUMN telegram_id BIGINT;

CREATE INDEX idx_users_telegram_id 
ON users(telegram_id) 
WHERE telegram_id IS NOT NULL;
```

### Message Sending

```go
func (s *Service) SendNotificationToUser(
    ctx context.Context,
    username string,
    message string,
) error {
    user, err := s.telegramRepo.GetUserByUsername(ctx, username)
    if err != nil {
        return fmt.Errorf("user not found: %w", err)
    }

    if user.TelegramID == nil {
        return errors.New("user has no telegram ID connected")
    }

    // Create user-specific adapter
    userAdapter := telegram.New(s.telegram.GetToken(), *user.TelegramID)
    return userAdapter.SendMessage(ctx, message, nil)
}
```

## Integration Points

### Export Service Integration

```go
// In unload excel service
func (s *Service) notifyExportCompletion(ctx context.Context, request *UnloadRequest) {
    if request.Username != "" {
        message := fmt.Sprintf(
            "✅ Экспорт завершен успешно\n📁 Файл готов к скачиванию\n🔗 Ссылка: %s",
            request.DownloadURL,
        )
        
        err := s.telegramService.SendNotificationToUser(
            ctx, 
            request.Username, 
            message,
        )
        if err != nil {
            log.Error().Err(err).Msg("Failed to send telegram notification")
        }
    }
}
```

### Authentication Service Integration

```go
// In auth service for account linking
func (s *Service) LinkTelegramAccount(ctx context.Context, username, code string) error {
    return s.telegramService.ConnectUser(ctx, code, username)
}
```

## Development

### Local Development Setup

1. **Create Bot with BotFather:**
   ```
   1. Message @BotFather on Telegram
   2. Use /newbot command
   3. Follow prompts to create bot
   4. Save the token
   ```

2. **Configure Local Environment:**
   ```bash
   export TELEGRAM_BOT_TOKEN="your_bot_token"
   export TELEGRAM_CHAT_ID="your_chat_id"
   export VAULT_ADDR="http://localhost:8200"
   export VAULT_TOKEN="your_vault_token"
   ```

3. **Start Services:**
   ```bash
   # Start database and vault
   docker-compose up -d postgres vault
   
   # Start API server
   make build && ./bin/daca-api
   
   # Start bot service
   ./bin/daca-cronjobs telegram_bot
   ```

### Testing

#### Unit Tests

```go
func TestConnectUser(t *testing.T) {
    // Mock setup
    mockRepo := &telegram.MockRepository{}
    mockVault := &vault.MockClient{}
    
    service := telegram.New(mockTelegram, mockRepo, mockVault)
    
    // Test successful connection
    err := service.ConnectUser(ctx, "123456", "testuser")
    assert.NoError(t, err)
    
    // Verify database update
    mockRepo.AssertCalled(t, "UpdateUserTelegramID", mock.Anything, "testuser", int64(12345))
}
```

#### Integration Tests

```go
func TestTelegramBotFlow(t *testing.T) {
    // Start test bot
    bot := startTestBot(t)
    defer bot.Stop()
    
    // Send /connect command
    response := bot.SendCommand("/connect")
    
    // Extract code from response
    code := extractCodeFromMessage(response)
    
    // Test API connection
    connectResp := callConnectAPI(code)
    assert.True(t, connectResp.Success)
}
```

### Monitoring and Logging

#### Key Metrics

- Bot response times
- Code generation success rate
- Account linking completion rate
- Notification delivery success
- Error rates by operation type

#### Log Patterns

```go
// Structured logging examples
log.Info().
    Int64("telegram_id", telegramID).
    Str("code", code).
    Msg("Generated connect code")

log.Error().
    Err(err).
    Str("username", username).
    Msg("Failed to send notification")
```

## Error Handling

### Common Error Scenarios

1. **Bot Token Invalid**
   ```go
   if strings.Contains(err.Error(), "401 Unauthorized") {
       log.Error().Msg("Invalid bot token - check configuration")
   }
   ```

2. **User Not Found**
   ```go
   if errors.Is(err, sql.ErrNoRows) {
       return fmt.Errorf("user not found: %s", username)
   }
   ```

3. **Code Expired**
   ```go
   if errors.Is(err, vault.ErrKeyNotFound) {
       return errors.New("code expired or invalid")
   }
   ```

4. **Vault Connectivity**
   ```go
   if strings.Contains(err.Error(), "connection refused") {
       log.Error().Msg("Cannot connect to Vault - check service status")
   }
   ```

### Retry Logic

```go
func (a *Adapter) SendMessageWithRetry(ctx context.Context, text string, retries int) error {
    for i := 0; i <= retries; i++ {
        err := a.SendMessage(ctx, text, nil)
        if err == nil {
            return nil
        }
        
        if i < retries {
            backoff := time.Duration(i+1) * time.Second
            time.Sleep(backoff)
        }
    }
    return fmt.Errorf("failed after %d retries", retries)
}
```

## Security Considerations

### Best Practices

1. **Token Security**
   - Store tokens in secure configuration
   - Use environment variables or secrets management
   - Rotate tokens regularly

2. **Code Generation**
   - Use cryptographically secure random generation
   - Short expiration times (5 minutes)
   - Single-use enforcement

3. **User Validation**
   - Verify user exists before linking
   - Check user permissions
   - Audit account linking events

4. **Rate Limiting**
   - Implement code generation limits
   - Prevent spam and abuse
   - Monitor unusual patterns

### Privacy Protection

- Minimal data collection
- No storage of message content
- Clear user consent process
- GDPR compliance considerations

## Troubleshooting

### Common Issues

1. **Bot Not Responding**
   - Check token validity
   - Verify network connectivity
   - Review bot service logs

2. **Code Generation Fails**
   - Check Vault connectivity
   - Verify Vault permissions
   - Review TTL configuration

3. **Notifications Not Delivered**
   - Check user telegram_id in database
   - Verify bot permissions
   - Test message formatting

4. **Account Linking Issues**
   - Verify user exists
   - Check code expiration
   - Review validation logic

### Debug Commands

```bash
# Check bot service logs
docker-compose logs telegram_bot

# Test Vault connectivity
vault kv get secret/telegram_code_123456

# Check database state
psql -d daca_db -c "SELECT username, telegram_id FROM users WHERE telegram_id IS NOT NULL;"

# Test bot manually
curl -X POST "https://api.telegram.org/bot${BOT_TOKEN}/sendMessage" \
  -H "Content-Type: application/json" \
  -d '{"chat_id": "CHAT_ID", "text": "Test message"}'
```

## Future Enhancements

### Planned Features

1. **Interactive Commands**
   - Export status queries
   - Account management
   - Settings configuration

2. **Advanced Notifications**
   - Customizable notification types
   - Delivery preferences
   - Notification history

3. **Admin Features**
   - System status commands
   - User management tools
   - Bulk notifications

4. **Multi-language Support**
   - Additional language options
   - User language preferences
   - Localized templates

---

This documentation provides comprehensive information about the Telegram Service implementation in the DACA API system. For additional technical details, refer to the source code and API reference documentation.