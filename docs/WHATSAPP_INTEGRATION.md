# WhatsApp Integration Guide

This document explains how to set up and use the real WhatsApp integration using the `go.mau.fi/whatsmeow` library.

## Overview

The MCP WhatsApp Server supports two modes:

1. **Mock Mode** (default) - For development and testing
2. **Real Mode** - Connects to actual WhatsApp Web API

## Configuration

### Enabling Real WhatsApp Integration

To enable real WhatsApp integration, update your `config/config.yaml`:

```yaml
whatsapp:
  use_real_client: true
  database_path: "./whatsapp_session.db"
  device_name: "MCP WhatsApp Server"
  connection_timeout: 60
```

### Environment Variables

You can also use environment variables:

```bash
export MCP_WHATSAPP_USE_REAL_CLIENT=true
export MCP_WHATSAPP_DATABASE_PATH="./whatsapp_session.db"
export MCP_WHATSAPP_DEVICE_NAME="My MCP Server"
```

## First-Time Setup

### 1. Start the Server

```bash
go run cmd/mcp-server/main.go -config config/config.yaml
```

### 2. QR Code Authentication

When starting with real WhatsApp integration for the first time, you'll see:

```
INFO Connecting to WhatsApp... (QR code may be required)
INFO QR code received - scan with WhatsApp mobile app

QR Code: 2@abc123def456...
Scan this QR code with your WhatsApp mobile app
```

### 3. Scan QR Code

1. Open WhatsApp on your mobile device
2. Go to **Settings** → **Linked Devices**
3. Tap **Link a Device**
4. Scan the QR code displayed in the terminal

### 4. Connection Success

Once authenticated, you'll see:

```
INFO Successfully connected to WhatsApp
INFO WhatsApp client connected
```

## Session Persistence

The WhatsApp session is stored in SQLite database (`whatsapp_session.db` by default). This means:

- ✅ **No need to scan QR code again** after first setup
- ✅ **Automatic reconnection** on server restart
- ✅ **Secure session storage** with encryption

## Available Features

### Real WhatsApp Integration Supports:

- ✅ **Send Messages** - Send text messages to any WhatsApp number
- ✅ **Bulk Messaging** - Send messages to multiple contacts with rate limiting
- ✅ **Media Messages** - Send images, documents, audio, video
- ✅ **Group Management** - Create and manage WhatsApp groups
- ✅ **Contact Management** - Retrieve your WhatsApp contacts
- ✅ **Connection Status** - Real-time connection monitoring
- ⚠️ **Message Status** - Basic implementation (requires local storage enhancement)
- ⚠️ **Chat History** - Requires local message storage implementation

### Rate Limiting

Real WhatsApp integration includes automatic rate limiting:

```yaml
whatsapp:
  rate_limit:
    messages_per_minute: 60
    bulk_batch_size: 10
    delay_between_batches: 1000 # milliseconds
```

## Usage Examples

### Send a Message

```json
{
  "method": "tools/call",
  "params": {
    "name": "send_message",
    "arguments": {
      "phone_number": "+1234567890",
      "message": "Hello from MCP WhatsApp Server!"
    }
  }
}
```

### Bulk Messaging

```json
{
  "method": "tools/call",
  "params": {
    "name": "send_bulk_messages",
    "arguments": {
      "recipients": [
        {
          "phone_number": "+1234567890",
          "message": "Hello {{name}}!",
          "variables": { "name": "John" },
          "priority": "high"
        },
        {
          "phone_number": "+0987654321",
          "message": "Welcome to our service!",
          "priority": "normal"
        }
      ],
      "batch_size": 5,
      "delay_between_batches": 2000
    }
  }
}
```

### Send Media

```json
{
  "method": "tools/call",
  "params": {
    "name": "send_media_message",
    "arguments": {
      "phone_number": "+1234567890",
      "media_path": "/path/to/image.jpg",
      "caption": "Check out this image!"
    }
  }
}
```

## Troubleshooting

### Common Issues

#### 1. QR Code Not Appearing

```bash
# Check if real client is enabled
grep "use_real_client" config/config.yaml

# Verify no existing session
rm whatsapp_session.db
```

#### 2. Connection Timeout

```bash
# Increase timeout in config
whatsapp:
  connection_timeout: 120
```

#### 3. Rate Limiting Errors

```bash
# Reduce message rate
whatsapp:
  rate_limit:
    messages_per_minute: 30
    bulk_batch_size: 5
```

#### 4. Database Errors

```bash
# Check database permissions
ls -la whatsapp_session.db

# Reset database
rm whatsapp_session.db
```

### Fallback to Mock Mode

If real WhatsApp connection fails, the server automatically falls back to mock mode:

```
WARN Failed to connect to WhatsApp, falling back to mock service
INFO Using mock WhatsApp service for development
```

## Security Considerations

### Session Security

- ✅ Session data is encrypted in SQLite database
- ✅ No credentials stored in plain text
- ✅ QR code authentication only

### Network Security

- ✅ Uses WhatsApp's official Web API protocol
- ✅ End-to-end encryption maintained
- ✅ No message content stored locally (by default)

### Access Control

- ⚠️ Secure your server - anyone with access can send messages
- ⚠️ Consider implementing authentication for production use
- ⚠️ Monitor rate limits to prevent abuse

## Production Deployment

### Recommended Settings

```yaml
whatsapp:
  use_real_client: true
  database_path: "/var/lib/mcp-whatsapp/session.db"
  device_name: "Production MCP Server"
  connection_timeout: 30

logging:
  level: "info"
  output: "file"
  file: "/var/log/mcp-whatsapp/server.log"

security:
  enable_auth: true
  api_keys: ["your-secure-api-key"]
```

### Docker Deployment

```dockerfile
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o mcp-server cmd/mcp-server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates sqlite
WORKDIR /root/
COPY --from=builder /app/mcp-server .
COPY config/ config/
VOLUME ["/root/data"]
EXPOSE 8080
CMD ["./mcp-server", "-config", "config/config.yaml"]
```

### Monitoring

Monitor these metrics in production:

- Connection status
- Message send rates
- Error rates
- Session health
- Database size

## Advanced Features

### Custom Event Handlers

The whatsmeow client supports custom event handlers for:

- Incoming messages
- Message receipts
- Presence updates
- Group events

### Message Storage

For full chat history and message status tracking, implement:

- Local message database
- Message status tracking
- Receipt handling
- Event logging

## Support

For issues with:

- **MCP Server**: Check GitHub issues
- **WhatsApp Integration**: Refer to go.mau.fi/whatsmeow documentation
- **Protocol Questions**: See MCP specification

## Changelog

### v1.0.0

- ✅ Initial whatsmeow integration
- ✅ QR code authentication
- ✅ Basic messaging features
- ✅ Session persistence
- ✅ Rate limiting
- ✅ Fallback to mock mode
