# Docker Services — Go Calculation Programs

Each folder is a self-contained Docker service running one Go program.

## Structure
```
docker-services/
├── prime/            # Prime number check
├── evenodd/          # Even or Odd check
├── factorial/        # Factorial calculation
├── fibonacci/        # Fibonacci series
├── armstrong/        # Armstrong number check
├── palindrome/        # Palindrome (number & string) check
├── gcdlcm/            # GCD & LCM calculation
├── sumdigits/         # Sum of digits
├── reversenumber/     # Reverse a number
├── perfectnumber/     # Perfect number check
└── docker-compose.yml
```

Each service folder contains:
- `main.go` — the Go program
- `Dockerfile` — multi-stage build (golang:1.22-alpine → alpine:latest)

## Build & Run a single service
```bash
cd prime
docker build -t prime-service .
docker run --rm prime-service
```

## Build & Run all services with Docker Compose
```bash
cd docker-services
docker compose up --build
```

This builds and runs all 10 containers, each printing its program's output and exiting.

## Notes
- Images are minimal (final stage is `alpine:latest` with just the compiled binary).
- Each program runs once and exits (no long-running server); remove `CMD` behavior or add a loop/HTTP server if you want them to run persistently.
