# Contributing to Photo Squirrel

Thank you for your interest in contributing to Photo Squirrel! This document provides guidelines and instructions for contributing to the project.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [How to Contribute](#how-to-contribute)
- [Development Workflow](#development-workflow)
- [Code Style Guidelines](#code-style-guidelines)
- [Testing](#testing)
- [Pull Request Process](#pull-request-process)
- [Reporting Bugs](#reporting-bugs)
- [Suggesting Features](#suggesting-features)

## Code of Conduct

This project adheres to a Code of Conduct that all contributors are expected to follow. Please read [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) before contributing.

## Getting Started

### Prerequisites

Before you begin, ensure you have the following installed:

- **Go 1.21+** - [Download](https://go.dev/dl/)
- **Node.js 20+** - [Download](https://nodejs.org/)
- **Wails CLI** - `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- **Git** - [Download](https://git-scm.com/downloads)
- **Redis** - For queue system (optional for basic development)

### Recommended Tools

- **Task** - Task runner for common operations - [Install](https://taskfile.dev/)
- **golangci-lint** - Go linter - `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest`
- **Air** - Live reload for Go - `go install github.com/cosmtrek/air@latest`

## Development Setup

1. **Fork and clone the repository**
   ```bash
   git clone https://github.com/YOUR_USERNAME/photosquirrel.git
   cd photosquirrel
   ```

2. **Install dependencies**
   ```bash
   # Backend dependencies
   go mod download

   # Frontend dependencies
   cd frontend && npm install && cd ..
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

4. **Run database migrations**
   ```bash
   task db-up
   ```

5. **Start development server**
   ```bash
   wails dev
   ```

## How to Contribute

### Types of Contributions

We welcome various types of contributions:

- 🐛 **Bug fixes** - Help us squash bugs
- ✨ **New features** - Add new functionality
- 📝 **Documentation** - Improve docs and examples
- 🧪 **Tests** - Increase test coverage
- 🎨 **UI/UX improvements** - Enhance the user interface
- ⚡ **Performance** - Optimize existing code
- 🔧 **Refactoring** - Improve code quality

### Finding Issues to Work On

- Check the [Issues](https://github.com/szehnder/photosquirrel/issues) page
- Look for `good first issue` labels for beginner-friendly tasks
- Look for `help wanted` labels for tasks that need contributors
- Check the project board for planned features

## Development Workflow

### Branch Naming

Use descriptive branch names following this pattern:

- `feature/description` - New features
- `fix/description` - Bug fixes
- `docs/description` - Documentation changes
- `refactor/description` - Code refactoring
- `test/description` - Test additions/improvements

Example: `feature/add-export-dialog` or `fix/thumbnail-loading`

### Commit Messages

Write clear, concise commit messages following conventional commits:

```
type(scope): subject

body (optional)

footer (optional)
```

**Types**:
- `feat` - New feature
- `fix` - Bug fix
- `docs` - Documentation changes
- `style` - Code style changes (formatting, etc.)
- `refactor` - Code refactoring
- `test` - Adding or updating tests
- `chore` - Maintenance tasks

**Examples**:
```
feat(classifier): add support for Google Gemini provider

fix(ui): resolve thumbnail loading issue in cluster view

docs(readme): update installation instructions for macOS

test(compare): improve coverage for duplicate detection
```

## Code Style Guidelines

### Go Code

- Follow standard Go formatting (`gofmt`, `goimports`)
- Use `golangci-lint` for linting
- Write descriptive variable and function names
- Add comments for exported functions and types
- Keep functions focused and concise
- Use dependency injection via `github.com/samber/do`

**Concurrency patterns**:
- Use worker pools with goroutines and channels
- Avoid mutexes and semaphores (project preference)
- Make worker pool sizes configurable

**Error handling**:
- Return errors up the call stack
- Don't log and return errors
- Use descriptive error messages

### TypeScript/Svelte Code

- Use TypeScript for type safety
- Follow project's Svelte 5 patterns
- Use descriptive component and variable names
- Keep components focused and reusable
- Use Tailwind CSS for styling

### Documentation

- Update relevant docs when changing functionality
- Add JSDoc comments for complex functions
- Include code examples where helpful

## Testing

### Running Tests

```bash
# Run all Go tests
go test ./...

# Run specific package tests
go test ./pkg/finder

# Run tests with coverage
go test -cover ./...

# Frontend type checking
cd frontend && npm run check
```

### Writing Tests

- Write tests for new features and bug fixes
- Aim for good test coverage (60%+ preferred)
- Use table-driven tests for Go code
- Mock external dependencies
- Test edge cases and error conditions

### Test File Organization

- Place tests next to the code they test
- Use `_test.go` suffix for Go tests
- Use Ginkgo/Gomega for BDD-style tests where appropriate

## Pull Request Process

1. **Create an issue first** (for non-trivial changes)
   - Discuss the change with maintainers
   - Get feedback on approach

2. **Create a feature branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **Make your changes**
   - Write clean, documented code
   - Add tests for new functionality
   - Update documentation as needed

4. **Run tests and linting**
   ```bash
   go test ./...
   golangci-lint run
   cd frontend && npm run check
   ```

5. **Commit your changes**
   ```bash
   git add .
   git commit -m "feat(scope): description"
   ```

6. **Push to your fork**
   ```bash
   git push origin feature/your-feature-name
   ```

7. **Create a Pull Request**
   - Use a clear, descriptive title
   - Reference related issues (e.g., "Fixes #123")
   - Describe what changed and why
   - Include screenshots for UI changes
   - Ensure CI/CD checks pass

8. **Respond to review feedback**
   - Be open to suggestions
   - Make requested changes promptly
   - Push updates to the same branch

### PR Requirements

- ✅ All tests pass
- ✅ Code follows project style guidelines
- ✅ Documentation updated (if applicable)
- ✅ Commit messages are clear and descriptive
- ✅ No merge conflicts with main branch
- ✅ PR description explains the changes

## Reporting Bugs

When reporting bugs, please include:

1. **Clear description** of the issue
2. **Steps to reproduce** the problem
3. **Expected behavior** vs actual behavior
4. **Screenshots** (if applicable)
5. **Environment details**:
   - OS (Windows/macOS/Linux)
   - Go version
   - Node.js version
   - Photo Squirrel version

Use the bug report template when creating an issue.

## Suggesting Features

We love feature suggestions! When suggesting features:

1. **Check existing issues** to avoid duplicates
2. **Describe the problem** the feature would solve
3. **Explain your proposed solution**
4. **Consider alternatives** you've thought about
5. **Add mockups/examples** if helpful

Use the feature request template when creating an issue.

## Questions?

- 💬 Open a [Discussion](https://github.com/szehnder/photosquirrel/discussions) for questions
- 🐛 Open an [Issue](https://github.com/szehnder/photosquirrel/issues) for bugs
- 📧 Contact maintainers (see README for contact info)

## License

By contributing to Photo Squirrel, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing to Photo Squirrel! 🐿️
