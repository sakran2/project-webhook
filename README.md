# Food Project Webhook

LINE Messaging API webhook server for food-related chatbot written in Go.

## Features

- LINE Messaging API integration
- Food menu and information responses
- Text, image, sticker, and location message handling
- Postback event handling
- Graceful shutdown
- Health check endpoint
- Docker support

## Prerequisites

- Go 1.21 or higher
- LINE Developers account with Messaging API channel

## Setup

### 1. Create LINE Messaging API Channel

1. Go to [LINE Developers Console](https://developers.line.biz/console/)
2. Create a new provider (or use existing)
3. Create a new Messaging API channel
4. Get your **Channel Secret** and **Channel Access Token**

### 2. Configure Environment Variables

```bash
cp .env.example .env
```

Edit `.env` file with your LINE credentials:

```env
LINE_CHANNEL_SECRET=your_channel_secret_here
LINE_CHANNEL_TOKEN=your_channel_access_token_here
```

### 3. Install Dependencies

```bash
make deps
```

### 4. Run the Server

```bash
make run
```

Or with environment variables:

```bash
LINE_CHANNEL_SECRET=xxx LINE_CHANNEL_TOKEN=yyy go run ./cmd/webhook
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/` | Health check |
| POST | `/webhook` | LINE webhook endpoint |
| POST | `/callback` | LINE webhook endpoint (alias) |

## Development

### Build

```bash
make build
```

### Run Tests

```bash
make test
```

### Format Code

```bash
make fmt
```

### Lint

```bash
make lint
```

## Docker

### Build Image

```bash
make docker-build
```

### Run Container

```bash
make docker-run
```

Or manually:

```bash
docker build -t project-webhook .
docker run -p 8080:8080 \
  -e LINE_CHANNEL_SECRET=xxx \
  -e LINE_CHANNEL_TOKEN=yyy \
  project-webhook
```

## Webhook Setup

1. Deploy your server to a public URL (e.g., using ngrok for development)
2. In LINE Developers Console, set the Webhook URL to:
   ```
   https://your-domain.com/webhook
   ```
3. Enable "Use webhook" option
4. Verify the webhook

### Using ngrok for Development

```bash
ngrok http 8080
```

Use the generated HTTPS URL as your webhook URL.

## Bot Commands

| Command | Response |
|---------|----------|
| เมนู | Show food menu |
| ข้าวผัด | Fried rice details |
| ผัดไทย | Pad Thai details |
| ต้มยำ | Tom Yum details |
| ส้มตำ | Som Tam details |
| แกงเขียวหวาน | Green curry details |
| สวัสดี | Welcome message |
| help | Usage instructions |

## Project Structure

```
project-webhook/
├── cmd/
│   └── webhook/
│       └── main.go           # Entry point
├── internal/
│   ├── api/
│   │   └── router.go         # HTTP routing
│   ├── config/
│   │   └── config.go         # Configuration
│   ├── handler/
│   │   └── webhook.go        # Webhook handlers
│   ├── line/
│   │   └── client.go         # LINE client
│   └── middleware/
│       └── middleware.go     # HTTP middleware
├── configs/                   # Configuration files
├── deployments/              # Docker, K8s configs
├── .env.example              # Environment template
├── .gitignore
├── Dockerfile
├── go.mod
├── Makefile
└── README.md
```

## License

MIT
