# Contributing to goqb

Thank you for your interest in contributing to goqb! This document provides guidelines to help you get started.

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/<your-username>/goqb.git`
3. Create a feature branch: `git checkout -b feature/my-feature`
4. Make your changes
5. Submit a pull request

## Development Setup

```bash
# Install dependencies
go mod download

# Run tests
go test ./... -race

# Run tests with coverage
go test ./... -race -coverprofile=coverage.out
go tool cover -html=coverage.out

# Check formatting
gofmt -s -l .

# Run static analysis
go vet ./...
```

## Code Standards

- All code must pass `gofmt -s` with no warnings
- All code must pass `go vet ./...` with no warnings
- New features must include tests
- Maintain or improve current test coverage (target: 80%+)
- All exported types, functions, and methods must have doc comments
- Use meaningful variable and function names

## Pull Request Guidelines

- Keep changes focused. One PR per feature or bug fix.
- Write clear commit messages that describe the "what" and "why"
- Include tests for new functionality
- Update documentation (README, USER-GUIDE) if behavior changes
- Ensure all CI checks pass before requesting review

## Reporting Bugs

When reporting a bug, please include:

- Go version (`go version`)
- Database and driver version
- Minimal reproduction code
- Expected vs actual behavior

## Feature Requests

Feature requests are welcome. Please open an issue describing the use case and proposed API before starting implementation.

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
