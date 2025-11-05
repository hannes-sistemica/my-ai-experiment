# Local AI Chat - Browser-Based ONNX Models

A modern, local-first AI chatbot that runs entirely in your browser using WebGPU-accelerated ONNX models. Chat with AI models without sending your data to any server.

## Features

- **Local Inference**: All AI processing happens in your browser using ONNX Runtime Web with WebGPU
- **Model Caching**: Downloaded models are cached in IndexedDB for instant reuse
- **Claude-Style UI**: Clean, modern chat interface inspired by Claude
- **Extensible**: Built with a tool/function calling bridge for browser API integration
- **Privacy-First**: Your conversations never leave your device

## Tech Stack

### Frontend
- **Vue 3** with TypeScript
- **Vite** for fast development
- **Tailwind CSS** for styling
- **shadcn-vue** for UI components
- **ONNX Runtime Web** for model inference (to be integrated)
- **IndexedDB** for model storage

### Backend
- **Go** with Echo framework
- Clean architecture (handler → service → repository)
- **slog** for structured logging
- **dotenv** for configuration
- Model serving endpoints

## Project Structure

```
my-ai-experiment/
├── frontend/                 # Vue 3 frontend
│   ├── src/
│   │   ├── components/      # UI components
│   │   │   ├── ui/         # Reusable UI components
│   │   │   ├── ChatInterface.vue
│   │   │   ├── ChatMessage.vue
│   │   │   └── ModelSelector.vue
│   │   ├── lib/            # Utilities and services
│   │   │   ├── api.ts      # Backend API client
│   │   │   ├── storage.ts  # IndexedDB wrapper
│   │   │   └── utils.ts    # Helper functions
│   │   └── App.vue
│   └── package.json
│
└── backend/                 # Go backend
    ├── cmd/server/         # Application entry point
    │   └── main.go
    ├── internal/
    │   ├── handler/        # HTTP handlers
    │   ├── service/        # Business logic
    │   ├── repository/     # Data access
    │   └── model/          # Data models
    ├── pkg/config/         # Configuration
    └── go.mod
```

## Getting Started

### Prerequisites
- Node.js 22+ and npm
- Go 1.24+
- Modern browser with WebGPU support

### Backend Setup

1. Navigate to backend directory:
   ```bash
   cd backend
   ```

2. Copy environment variables:
   ```bash
   cp .env.example .env
   ```

3. Install dependencies:
   ```bash
   go mod tidy
   ```

4. Run the server:
   ```bash
   go run cmd/server/main.go
   ```

   The backend will start on `http://localhost:8080`

### Frontend Setup

1. Navigate to frontend directory:
   ```bash
   cd frontend
   ```

2. Install dependencies:
   ```bash
   npm install
   ```

3. Start the development server:
   ```bash
   npm run dev
   ```

   The frontend will start on `http://localhost:5173`

## Usage

1. Open your browser and navigate to `http://localhost:5173`
2. Select a model from the model selector
3. Download the model (it will be cached in your browser)
4. Start chatting!

## API Endpoints

### Backend

- `GET /health` - Health check endpoint
- `GET /api/models` - List available models
- `GET /api/models/:id/download` - Download a specific model

## Roadmap

- [x] Basic project structure
- [x] Claude-style UI
- [x] Model selection interface
- [x] Backend API for model serving
- [x] IndexedDB caching
- [ ] ONNX Runtime Web integration
- [ ] WebGPU acceleration
- [ ] Real model inference
- [ ] Tool/function calling bridge
- [ ] Browser extension support
- [ ] Streaming responses
- [ ] Model quantization support

## Development

### Backend
```bash
cd backend
go run cmd/server/main.go
```

### Frontend
```bash
cd frontend
npm run dev
```

## Environment Variables

### Backend (.env)
```
PORT=8080
HOST=0.0.0.0
LOG_LEVEL=info
MODELS_DIR=./models
```

## Contributing

This is an experimental project. Feel free to open issues or submit PRs!

## License

MIT
