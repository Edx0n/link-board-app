# Link Board

![badge0](https://img.shields.io/badge/React-18-61dafb?logo=react&logoColor=white) ![badge1](https://img.shields.io/badge/Vite-5-646cff?logo=vite&logoColor=white) ![badge2](https://img.shields.io/badge/TypeScript-5-3178c6?logo=typescript&logoColor=white) ![badge3](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white) ![badge4](https://img.shields.io/badge/Echo-4-007D9C)

Collaborative link kanban — drop URLs into columns (To read / Reading / Done), with auto-fetched titles, tags, per-board members, weekly digest.

## Architecture

This is a fullstack monorepo:

- **`frontend/`** — React + Vite + Zustand (TypeScript)
- **`backend/`** — Go + Echo

Each side has its own README inside its folder with stack-specific instructions.

## Quick start

```bash
# 1. Start the API
cd backend
go mod tidy && go run .

# 2. In a second terminal, start the web app
cd frontend
npm install && npm run dev
```

The frontend expects the backend to be running on its default port. Adjust `VITE_API_URL` (or the equivalent env variable in `frontend/`) if you change it.

## Project structure

```
link-board-app/
├── backend/         # Go + Echo
├── frontend/        # React + Vite + Zustand (TypeScript)
└── README.md        # this file
```

## License

MIT

## Author

Built by [@Edx0n](https://github.com/Edx0n)
