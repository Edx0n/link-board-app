# Link Board API

![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![Echo](https://img.shields.io/badge/Echo-4-007D9C)

## Overview
Backend service for the Link Board collaborative kanban application.

## Tech Stack
- Go 1.22
- Echo v4 Framework

## Getting Started
1. `go mod tidy`
2. `go run main.go`

## API Reference
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| GET | /links | List all links |
| POST | /links | Create a new link |
| GET | /links/:id | Get specific link |
| PUT | /links/:id | Update link status |
| DELETE | /links/:id | Remove link |
| GET | /stats | Get link status summary |

## Author
Built by [@Edx0n](https://github.com/Edx0n)