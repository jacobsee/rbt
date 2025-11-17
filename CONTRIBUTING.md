# Contributing to rbt

Thank you for your interest in contributing to rbt! This document provides guidelines and instructions for contributing.

## Development Setup

1. **Prerequisites**
   - Go 1.21 or later
   - Git

2. **Clone and Setup**
   ```bash
   git clone https://github.com/jacobsee/rbt.git
   cd rbt
   go mod download
   ```

3. **Build and Run**
   ```bash
   make build
   ./rbt
   ```

## Project Structure

```
rbt/
├── cmd/rbt/              # Application entry point
│   └── main.go           # CLI flag parsing, app initialization
├── internal/
│   ├── app/              # Business logic layer
│   │   ├── app.go        # Application state management
│   │   ├── commit.go     # Commit parsing and types
│   │   └── git.go        # Git operations wrapper
│   ├── config/           # Configuration management
│   │   └── config.go     # Config loading, defaults
│   └── ui/               # User interface layer
│       ├── ui.go         # Main UI model and view routing
│       ├── components/   # Reusable UI components
│       ├── models/       # UI models and messaging
│       └── views/        # View implementations
```

## Architecture Principles

### Separation of Concerns

- **`internal/app`**: Pure business logic, no UI dependencies
- **`internal/config`**: Configuration only, no business logic
- **`internal/ui`**: UI only, delegates to app layer

### The Elm Architecture

The application uses [Bubble Tea](https://github.com/charmbracelet/bubbletea), which implements The Elm Architecture:

- **Model**: Application state
- **Update**: Message handling, state transitions
- **View**: Rendering based on current state

All views implement the `models.View` interface for consistent lifecycle management.

## Code Style

### Go Conventions

- Use `gofmt` for formatting (run automatically with `make check`)
- Run `go vet` to catch common issues
- Follow [Effective Go](https://go.dev/doc/effective_go) guidelines

### Naming Conventions

- Exported types/functions: `PascalCase`
- Unexported: `camelCase`
- Acronyms: `HTTPServer`, `URLPath` (all caps in names)

### Error Handling

- Always check and handle errors
- Wrap errors with context: `fmt.Errorf("operation failed: %w", err)`
- Don't panic in library code

### Documentation

- Comment all exported symbols
- Use complete sentences
- Include examples for complex functions

### Best Practices

1. **Keep functions small and focused** - Each function should do one thing well
2. **Minimize dependencies** - Only add external dependencies when necessary
3. **Write tests** - Use table-driven tests when possible
4. **Use the config system** - Avoid hardcoded values
5. **Follow existing patterns** - Look at similar code for consistency

## Making Changes

1. **Create a Branch**

   ```bash
   git checkout -b feature/my-new-feature
   ```

2. **Make Your Changes**

   - Write clean, documented code
   - Follow the existing architecture patterns
   - Add tests for new functionality

3. **Test Your Changes**

   ```bash
   make check  # Runs fmt, vet, and tests
   ```

4. **Commit**

   ```bash
   git add .
   git commit -m "Add feature: description"
   ```

## Testing

Tests live alongside source files (`*_test.go`). Use table-driven tests for parsing logic and business logic.

```bash
# Run all tests
make test

# Run tests with coverage
go test -cover ./...

# Run tests for a specific package
go test ./internal/config
```

### Test Structure Example

```go
func TestParseCommit(t *testing.T) {
    tests := []struct {
        name    string
        subject string
        want    CommitType
    }{
        {
            name:    "carry commit",
            subject: "UPSTREAM: <carry>: Fix bug",
            want:    CommitTypeCarry,
        },
        // more test cases...
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := ParseCommitType(tt.subject)
            if got != tt.want {
                t.Errorf("got %v, want %v", got, tt.want)
            }
        })
    }
}
```

## Development Guidelines

### General Principles

- Keep business logic in `internal/app` (no UI dependencies)
- Keep UI code in `internal/ui` (delegates to app layer)
- Write tests for new features
- Update documentation (README, USAGE) when adding user-facing features
- Follow existing code patterns
- Keep functions small and focused

### When Adding New Features

**Adding a New View:**
See [AGENTS.md](AGENTS.md) for detailed technical guidance. The key steps are:

1. Define the view type in `models/view.go`
2. Create the view file in `views/`
3. Implement the `View` interface
4. Register in the UI router

**Adding Configuration Options:**

1. Update the `Config` struct in `config/config.go`
2. Update `GetDefault()` with sensible defaults
3. Document in `.rbt.example`
4. Update README.md if it affects users

**Creating Reusable Components:**

- Add to `ui/components/`
- Keep components pure and stateless when possible
- Use [Lip Gloss](https://github.com/charmbracelet/lipgloss) for consistent styling

**Adding Git Operations:**

- Add methods to `GitService` in `internal/app/git.go`
- Test git commands manually before implementing
- Handle errors with context
- Check working directory is correct

## Debugging Tips

### TUI Development

- Use `tea.WithAltScreen()` in production
- For debugging, temporarily remove alt screen to see panic traces
- Add debug logging to a file (not stdout, which interferes with TUI)

### Git Operations

- Test git commands manually first
- Check command output in error messages
- Verify working directory is correct

## Pull Request Process

1. Update README.md with details of changes if needed
2. Update CHANGELOG.md (if exists) with your changes
3. Ensure all tests pass
4. Request review from maintainers

## Questions?

Feel free to open an issue for discussion before starting work on major changes.

## License

By contributing, you agree that your contributions will be licensed under the Apache 2.0 License.
