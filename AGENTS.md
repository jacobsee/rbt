# AGENTS.md

This file provides technical guidance for AI coding assistants working with the `rbt` (Rebase Toolkit) codebase.

## Project Overview

`rbt` is a Terminal User Interface (TUI) application written in Go that helps teams manage downstream forks by tracking which patches need to be carried forward during rebases. It provides visual commit tracking with categorization (carry, drop, pending upstream) and assists with the rebase process.

**Key Technologies:**
- Go 1.21+
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework based on The Elm Architecture
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [go-diff](https://github.com/sergi/go-diff) - Diff algorithms

## Architecture

### Directory Structure

```
rbt/
├── cmd/rbt/              # Application entry point
│   └── main.go           # CLI flag parsing, app initialization
├── internal/
│   ├── app/              # Business logic layer
│   │   ├── app.go        # Application state management
│   │   ├── commit.go     # Commit parsing and types
│   │   ├── commit_test.go
│   │   └── git.go        # Git operations wrapper
│   ├── config/           # Configuration management
│   │   ├── config.go     # Config loading, defaults
│   │   └── config_test.go
│   └── ui/               # User interface layer
│       ├── ui.go         # Main UI model and view routing
│       ├── components/   # Reusable UI components
│       │   └── styles.go # Shared Lip Gloss styles
│       ├── models/       # UI models and messaging
│       │   └── view.go   # View interface, message types
│       └── views/        # View implementations
│           ├── commits.go         # Main commit list view
│           ├── compare.go         # Side-by-side diff view
│           ├── help.go            # Help screen
│           ├── rebase_form.go     # Rebase configuration form
│           └── rebase_progress.go # Rebase progress tracker
```

### Architecture Principles

1. **Separation of Concerns**
   - `internal/app`: Pure business logic, no UI dependencies
   - `internal/config`: Configuration only, no business logic
   - `internal/ui`: UI only, delegates to app layer

2. **The Elm Architecture** (via Bubble Tea)
   - **Model**: Application state
   - **Update**: Message handling, state transitions
   - **View**: Rendering based on current state

3. **View System**
   - All views implement `models.View` interface
   - Navigation via message passing (`models.NavigateMsg`)
   - Views are self-contained and composable

## Key Domain Concepts

### Commit Types

The app recognizes commits with these prefixes in the subject line:

- `UPSTREAM: <carry>:` - Downstream-specific patches to carry forward indefinitely
- `UPSTREAM: <drop>:` - Commits that shouldn't be carried forward (e.g., generated files)
- `UPSTREAM: 12345:` - Pull requests opened upstream but not yet merged

These are parsed in `internal/app/commit.go` using regex patterns.

### Commit Status

- **PRESENT** - Downstream commit exists on current branch (after most recent merge)
- **MISSING** - Downstream commit not found on current branch
- **NEW** - Commit on current branch that wasn't in downstream

### Git Operations

Git commands are executed via `internal/app/git.go` (`GitService`), which wraps `exec.Command` calls. This provides:
- Commit listing with parsing
- Branch comparison
- Merge base detection
- Cherry-pick operations
- Rebase state management

## Implementation Patterns

### View State Management

```go
type MyView struct {
    app      *app.App
    cursor   int
    items    []string
    width    int
    height   int
}
```

### Keyboard Handling

```go
case tea.KeyMsg:
    switch msg.String() {
    case "q", "esc":
        return v, models.Navigate(models.ViewHome)
    case "up", "k":
        v.cursor--
    case "down", "j":
        v.cursor++
    case "enter":
        // action
    }
```

### Window Resize Handling

```go
case tea.WindowSizeMsg:
    v.width = msg.Width
    v.height = msg.Height
```

### Message Passing Patterns

#### Navigation

```go
return v, models.Navigate(models.ViewHome)
```

#### Error Handling

```go
return v, models.ShowError(fmt.Errorf("operation failed"))
```

#### Custom Messages

```go
type MyCustomMsg struct {
    Data string
}

// In Update()
case MyCustomMsg:
    // handle message
```

#### Async Operations

```go
func doAsyncWork() tea.Msg {
    result := someOperation()
    return MyResultMsg{Result: result}
}

// In Init() or Update()
return tea.Cmd(doAsyncWork)
```

## Common Development Tasks

### Adding a New View

1. **Define the view type** in `internal/ui/models/view.go`:
   ```go
   const (
       ViewHome ViewType = iota
       ViewHelp
       // ... existing views
       ViewMyNewView  // Add here
   )
   ```

2. **Create the view file** in `internal/ui/views/mynewview.go`:
   ```go
   package views
   
   import (
       tea "github.com/charmbracelet/bubbletea"
       "github.com/jacobsee/rbt/internal/app"
       "github.com/jacobsee/rbt/internal/ui/models"
   )
   
   type MyNewView struct {
       app *app.App
       // ... view state
   }
   
   func NewMyNewView(app *app.App) *MyNewView {
       return &MyNewView{app: app}
   }
   
   func (v *MyNewView) Init() tea.Cmd {
       return nil
   }
   
   func (v *MyNewView) Update(msg tea.Msg) (models.View, tea.Cmd) {
       switch msg := msg.(type) {
       case tea.KeyMsg:
           // Handle input
       case tea.WindowSizeMsg:
           // Handle resize
       }
       return v, nil
   }
   
   func (v *MyNewView) View() string {
       return "My new view"
   }
   
   func (v *MyNewView) Type() models.ViewType {
       return models.ViewMyNewView
   }
   ```

3. **Register in `internal/ui/ui.go`** in the `navigateTo` method:
   ```go
   case models.ViewMyNewView:
       newView = views.NewMyNewView(m.app)
   ```

4. **Navigate from another view**:
   ```go
   return v, models.Navigate(models.ViewMyNewView)
   ```

### Adding Configuration Options

1. **Update struct** in `internal/config/config.go`:
   ```go
   type Config struct {
       Git         GitConfig      `yaml:"git"`
       MyNewConfig MyNewConfig    `yaml:"mynewconfig"`
   }
   
   type MyNewConfig struct {
       Setting string `yaml:"setting"`
   }
   ```

2. **Update defaults** in `GetDefault()`:
   ```go
   MyNewConfig: MyNewConfig{
       Setting: "default value",
   }
   ```

3. **Update `.rbt.example`** with documentation

4. **Access in code**:
   ```go
   value := app.Config.MyNewConfig.Setting
   ```

### Adding Git Operations

Add new methods to `GitService` in `internal/app/git.go`:

```go
func (g *GitService) MyNewGitOperation(args ...string) (string, error) {
    cmd := exec.Command("git", args...)
    cmd.Dir = g.repoPath
    output, err := cmd.CombinedOutput()
    if err != nil {
        return "", fmt.Errorf("git operation failed: %w: %s", err, output)
    }
    return string(output), nil
}
```

### Creating Reusable Components

Add to `internal/ui/components/`:

```go
package components

import "github.com/charmbracelet/lipgloss"

var MyComponentStyle = lipgloss.NewStyle().
    Foreground(lipgloss.Color("205")).
    Bold(true)

func RenderMyComponent(content string) string {
    return MyComponentStyle.Render(content)
}
```

## Important Implementation Details

### Merge Commit Detection

The app automatically detects the most recent merge commit to ensure proper presence checking:

```bash
git log HEAD ^downstream-master --merges --oneline -1
```

Commits are only marked as `PRESENT` if they exist after this merge point, preventing false positives from old commits.

### Commit Matching

Commits are matched by their **exact subject line** (first line of commit message). The matching logic is in `commit.go`:

```go
func (c *Commit) MatchesSubject(otherSubject string) bool {
    return strings.TrimSpace(c.Subject) == strings.TrimSpace(otherSubject)
}
```

This means if commit messages change during cherry-pick, they won't be detected as the same commit.

### Rebase State Tracking

The update rebase feature uses a JSON state file (`.rbt-rebase-<branch>.json`) to track:
- Which commits have been cherry-picked
- Which had conflicts that were resolved
- Current progress

This allows resuming interrupted rebases.

## Debugging Tips

1. **TUI Development**
   - Use `tea.WithAltScreen()` in production
   - For debugging, temporarily remove alt screen to see panic traces
   - Add debug logging to a file (not stdout, which interferes with TUI)

2. **Git Operations**
   - Test git commands manually first
   - Check command output in error messages
   - Verify working directory is correct

3. **View Issues**
   - Check window size is passed correctly
   - Verify message routing in `ui.go`
   - Ensure view state is initialized

## Resources

- [Bubble Tea Documentation](https://github.com/charmbracelet/bubbletea)
- [Lip Gloss Documentation](https://github.com/charmbracelet/lipgloss)
- [The Elm Architecture](https://guide.elm-lang.org/architecture/)
- [Effective Go](https://go.dev/doc/effective_go)

## License

This project is licensed under the Apache 2.0 License. All contributions should be compatible with this license.
