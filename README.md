# CSV Parse API

![badge0](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![badge1](https://img.shields.io/badge/Echo-4-007D9C)

## Overview
High-performance CSV to JSON transformation API. Built for simplicity and speed.

## Features
- RESTful CRUD for CSV datasets
- Schema-aware structure definition
- Fast in-memory storage
- Row count analytics

## Tech Stack
- Go 1.22
- Echo Framework

## Getting Started
1. `go mod tidy`
2. `go run .`

## API Reference
| Method | Path | Description |
|---|---|---|
| GET | /csv | List all datasets |
| POST | /csv | Upload new dataset |
| GET | /csv/:id | Retrieve dataset |
| PUT | /csv/:id | Update dataset |
| DELETE | /csv/:id | Remove dataset |
| GET | /csv/:id/summary | Get row count |

## Project Structure
- `internal/handlers` (HTTP logic)
- `internal/models` (Data structs)
- `internal/store` (In-memory storage)

## Available Scripts
- `go run .` : Starts the server

## License
MIT

## Author
Built by [@Edx0n](https://github.com/Edx0n)