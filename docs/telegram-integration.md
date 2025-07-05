# Telegram Integration

The DACA API includes comprehensive Telegram bot integration for real-time user notifications and secure account linking. This document covers setup, configuration, and usage of the Telegram integration features.

## Overview

The Telegram integration provides:

- **Real-time Notifications**: Automated alerts for export completions, failures, and system events
- **Secure Account Linking**: Temporary 6-digit codes for connecting Telegram accounts to DACA users
- **Multi-language Support**: Bot interface in Russian for the target audience
- **Background Processing**: Standalone bot service with automatic message handling

## Architecture

### Components

1. **Telegram Bot Service** (`cmd/cronjobs/telegram_bot/`)
   - Standalone polling service
   - Command handling and user interaction
   - Integration with DACA user management

2. **Telegram Adapter** (`internal/adapter/telegram/`)
   - Telegram API client wrapper
   - Message sending functionality
   - Error handling and logging

3. **Telegram Service Layer** (`internal/service/telegram/`)
   - Business logic for bot operations
   - Connect code generation and validation
   - User notification management

4. **Database Integration**
   - User table with `telegram_id` field
   - Secure code storage via HashiCorp Vault

## Bot Setup

### 1. Create Telegram Bot

1. Contact [@BotFather](https://t.me/botfather) on Telegram
2. Use `/newbot` command to create a new bot
3. Follow the prompts to set bot name and username
4. Save the bot token provided by BotFather

### 2. Configuration

Add Telegram configuration to your `config.yaml`:

```yaml
telegram:
  token: "YOUR_BOT_TOKEN_HERE"
  chat_id: YOUR_CHAT_ID_HERE  # For system notifications
```

### 3. Environment Setup

For local development, update `config/config_local.yaml`:

```yaml
telegram:
  token: "${TELEGRAM_BOT_TOKEN}"
  chat_id: ${TELEGRAM_CHAT_ID}
```

Set environment variables:

```bash
export TELEGRAM_BOT_TOKEN="your_bot_token"
export TELEGRAM_CHAT_ID="your_chat_id"
```

## User Account Linking

### Process Flow

1. **User Initiation**
   - User starts conversation with bot: `/start`
   - User requests connection: `/connect`

2. **Code Generation**
   - Bot generates secure 6-digit code
   - Code stored in Vault with 5-minute TTL
   - Code sent to user via Telegram

3. **Account Linking**
   - User enters code in DACA web interface
   - System validates code and links accounts
   - User receives confirmation message

4. **Notification Setup**
   - Linked users receive automated notifications
   - Export completions, failures, and status updates

### Bot Commands

- `/start` - Welcome message and bot introduction
- `/connect` - Generate account linking code
- `/help` - Display available commands and usage

### Security Features

- **Temporary Codes**: 6-digit codes with 5-minute expiration
- **Vault Storage**: Secure storage with automatic cleanup
- **Unique Validation**: Prevents code reuse and conflicts
- **User Verification**: Links only to authenticated DACA users

## API Integration

### Telegram Service gRPC API

```protobuf
service TelegramService {
  rpc Connect (ConnectRequest) returns (ConnectResponse);
}

message ConnectRequest {
  string code = 1 [(google.api.field_behavior) = REQUIRED];
}

message ConnectResponse {
  bool success = 1 [(google.api.field_behavior) = REQUIRED];
  string message = 2 [(google.api.field_behavior) = REQUIRED];
}
```

### REST API Endpoint

```
POST /v1/telegram/auth/connect
Content-Type: application/json

{
  "code": "123456"
}
```

## Notification System

### Notification Types

1. **Export Notifications**
   - Export processing started
   - Export completed successfully
   - Export failed with error details

2. **System Notifications**
   - Account linking confirmations
   - Security alerts
   - System maintenance updates

### Message Templates

All messages are in Russian for the target audience:

```
🚀 Обработка экспорта начата
📄 Тип: {export_type}
⏰ Время: {timestamp}

✅ Экспорт завершен успешно
📁 Файл готов к скачиванию
🔗 Ссылка: {download_url}

❌ Ошибка при обработке экспорта
📋 Детали: {error_message}
🔄 Попробуйте позже
```

### Integration Points

Notifications are automatically sent from:

- **Unload Excel Service**: Export status updates
- **Background Jobs**: Processing completions and failures
- **Authentication Service**: Account linking confirmations
- **System Events**: Error alerts and maintenance notices

## Development

### Running the Bot Locally

1. **Start the bot service:**
   ```bash
   make build
   ./bin/daca-cronjobs telegram_bot
   ```

2. **With Docker Compose:**
   ```bash
   docker-compose up telegram_bot
   ```

### Testing Bot Functionality

1. **Send test message to your bot**
2. **Try account linking flow:**
   - Use `/connect` command
   - Enter code in DACA interface
   - Verify account linking

3. **Test notifications:**
   - Trigger export process
   - Check notification delivery

### Code Structure

```
internal/
├── adapter/telegram/
│   └── adapter.go          # Telegram API client
├── app/telegram/
│   ├── connect.go          # Account linking logic
│   └── service.go          # Application service
├── service/telegram/
│   ├── service.go          # Business logic
│   ├── connect_code_store.go # Vault integration
│   ├── notify_unload.go    # Export notifications
│   └── notify_close_indicator.go # Status notifications
└── repository/telegram/
    └── repository.go       # Database operations

cmd/cronjobs/telegram_bot/
└── main.go                 # Bot polling service
```

## Configuration Options

### Bot Settings

```yaml
telegram:
  token: string         # Bot token from BotFather
  chat_id: int64       # Default chat for system notifications
```

### Vault Integration

```yaml
vault:
  address: string       # Vault server address
  token: string        # Vault authentication token
```

### Code Generation

- **Code Length**: 6 digits
- **Expiration**: 5 minutes
- **Storage**: HashiCorp Vault KV v2
- **Cleanup**: Automatic on expiration/usage

## Monitoring and Logging

### Log Levels

- **Info**: Bot startup, code generation, successful operations
- **Debug**: Message handling, API calls, detailed flow
- **Error**: API failures, Vault issues, processing errors
- **Warn**: Code expiration, validation failures

### Metrics

Monitor these key metrics:

- Bot message response times
- Code generation success rate
- Account linking completion rate
- Notification delivery success
- Vault operation latency

### Health Checks

- Telegram API connectivity
- Vault service availability
- Database connection status
- Bot polling service health

## Troubleshooting

### Common Issues

1. **Bot Not Responding**
   - Check bot token validity
   - Verify network connectivity
   - Review bot service logs

2. **Code Generation Failures**
   - Check Vault connectivity
   - Verify Vault token permissions
   - Review TTL configuration

3. **Account Linking Issues**
   - Verify user exists in database
   - Check code expiration timing
   - Review validation logic

4. **Notification Delivery Problems**
   - Check user telegram_id in database
   - Verify bot permissions
   - Review message formatting

### Debug Commands

```bash
# Check bot service logs
docker-compose logs telegram_bot

# Test Vault connectivity
vault status

# Verify database connection
psql -h localhost -U user -d daca_db -c "SELECT username, telegram_id FROM users WHERE telegram_id IS NOT NULL;"
```

## Security Considerations

### Best Practices

1. **Token Security**
   - Store bot tokens securely
   - Use environment variables
   - Rotate tokens regularly

2. **Code Validation**
   - Short expiration times (5 minutes)
   - Single-use codes
   - Secure random generation

3. **User Privacy**
   - Minimal data collection
   - Secure storage practices
   - Clear privacy policies

4. **Access Control**
   - Verify user permissions
   - Regional access restrictions
   - Role-based notifications

### Vault Security

- Use dedicated Vault policies
- Implement proper authentication
- Monitor secret access logs
- Regular token rotation

## Future Enhancements

### Planned Features

1. **Interactive Commands**
   - Export status queries
   - Account management
   - Settings configuration

2. **Enhanced Notifications**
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
   - Localized message templates

---

This documentation provides a comprehensive guide for implementing and maintaining the Telegram integration in the DACA API system. For additional support, refer to the main project documentation and API reference.