# Using rbt - Rebase Toolkit

This guide provides practical examples for using rbt to manage your downstream fork.

## Quick Start

### 1. Configuration

Create a `.rbt` file in your repository root:

```yaml
git:
  upstream_branch: "upstream-master"    # Your upstream remote's main branch
  downstream_branch: "downstream-master" # Your downstream fork's main branch
```

### 2. Run rbt

From your repository root:

```bash
rbt
```

Or if you're in a subdirectory:

```bash
rbt --config /path/to/your/.rbt
```

## Understanding the Display

When you run rbt, you'll see a two-column view:

```
COMMIT                                                                           STATUS
────────────────────────────────────────────────────────────────────────────────────────
[carry] Add custom authentication middleware                                    ✓ PRESENT
[drop] Update generated API documentation                                       ✗ MISSING
[PR#12345] Fix memory leak in connection pool                                   ✓ PRESENT
[carry] New feature added during rebase                                         + NEW
```

- **Left Column**: Commit messages from downstream and current branch
  - `[carry]` - Patches to carry forward indefinitely
  - `[drop]` - Commits to skip (e.g., generated files)
  - `[PR#12345]` - Pending upstream PRs

- **Right Column**: Status on current branch
  - `✓ PRESENT` - Commit from downstream is on your current branch
  - `✗ MISSING` - Commit from downstream needs to be applied
  - `+ NEW` - Commit on current branch that wasn't in downstream (newly added)

## Typical Workflow

### Scenario: Rebasing Your Fork

1. **Fetch latest upstream changes**:
   ```bash
   git fetch upstream
   git checkout downstream-master
   ```

2. **Create a rebase branch**:
   ```bash
   git checkout -b rebase-2024-11
   git rebase upstream-master
   ```

3. **Run rbt to check status**:
   ```bash
   rbt
   ```

4. **Review the list**:
   - `✓ PRESENT` commits are already on your branch (good!)
   - `✗ MISSING` commits need to be applied
   - `+ NEW` commits you've added during rebase (review to ensure they're correct)

5. **Apply missing commits**:
   ```bash
   # For each MISSING commit, either:
   # - Cherry-pick if it's a carry or PR commit
   git cherry-pick <commit-hash>

   # - Regenerate if it's a drop commit
   make generate  # or whatever your regeneration command is
   ```

6. **Refresh rbt** by pressing `r` to see updated status

7. **When all necessary commits are PRESENT**:
   ```bash
   git push origin rebase-2024-11
   # Create PR to merge into downstream-master
   ```

## Commit Prefix Guidelines

### UPSTREAM: &lt;carry&gt;:

Use for downstream-specific patches that will never go upstream.

**Examples**:
```
UPSTREAM: <carry>: Add company-specific branding
UPSTREAM: <carry>: Configure custom rate limits
UPSTREAM: <carry>: Integrate with internal auth system
```

**When to use**: Features specific to your organization that don't make sense upstream.

### UPSTREAM: &lt;drop&gt;:

Use for commits that shouldn't be carried forward.

**Examples**:
```
UPSTREAM: <drop>: Update auto-generated proto files
UPSTREAM: <drop>: Regenerate API docs
UPSTREAM: <drop>: Update vendored dependencies
```

**When to use**: Files that should be regenerated rather than merged.

### UPSTREAM: 12345:

Use for commits that have PRs open upstream.

**Examples**:
```
UPSTREAM: 12345: Fix race condition in cache
UPSTREAM: 67890: Add support for new API version
UPSTREAM: 13579: Improve error messages
```

**When to use**: Fixes or features that you need now but are waiting for upstream review.

**When to remove**: Once the PR is merged upstream, you can drop this commit since it will come through the upstream sync.

## Navigation

### Keyboard Shortcuts

- `↑`/`↓` or `j`/`k` - Navigate the commit list
- `r` - Refresh commit status
- `?` or `h` - Show help
- `q` or `Ctrl+C` - Quit

## Tips and Best Practices

### 1. Keep Commit Messages Consistent

Always use the exact prefix format:
- ✅ `UPSTREAM: <carry>: Message`
- ✅ `UPSTREAM: 12345: Message`
- ❌ `UPSTREAM:<carry>: Message` (missing space)
- ❌ `upstream: <carry>: Message` (lowercase)

### 2. Update PR Numbers

When opening a PR upstream, update your commit message:

```bash
# Before opening PR
git commit -m "UPSTREAM: <carry>: Fix memory leak"

# After opening PR #12345
git rebase -i HEAD~1
# Change commit message to:
# UPSTREAM: 12345: Fix memory leak
```

### 3. Clean Up Merged PRs

Regularly check if your `UPSTREAM: 12345:` commits have been merged upstream:

```bash
# Check if PR #12345 is in upstream-master
git log upstream-master | grep "Fix memory leak"

# If found, you can drop the downstream commit on next rebase
```

### 4. Use Drop Commits Wisely

Mark commits as `<drop>` if they:
- Are auto-generated files
- Should be regenerated from source
- Are temporary workarounds that will be replaced

Don't use `<drop>` for commits that need to be maintained.

## Troubleshooting

### "Error: not a git repository"

Make sure you're running rbt from within a git repository.

### "Error: failed to get merge base"

This happens if the upstream or downstream branches don't exist or aren't configured correctly.

Check your `.rbt` file and verify:
```bash
git branch -a | grep upstream-master
git branch -a | grep downstream-master
```

### "No UPSTREAM:* commits found"

This means there are no downstream patches with the `UPSTREAM:` prefix.

Either:
1. You don't have any downstream patches yet
2. Your commits don't follow the naming convention

Check your commit history:
```bash
git log downstream-master --oneline | grep UPSTREAM
```

### Commits Showing as MISSING When They're There

This can happen if the commit message changed slightly during cherry-pick.

rbt matches commits by their subject line. Make sure the commit message (first line) is identical.

## Advanced Usage

### Using Different Branch Names

You can customize branch names in your `.rbt` file:

```yaml
git:
  upstream_branch: "origin/main"
  downstream_branch: "fork/main"
```

### Automatic Merge Commit Detection

rbt automatically detects the most recent merge commit to ensure stricter presence checking. It uses:

```bash
git log HEAD ^downstream-master --merges --oneline -1
```

This means commits are only marked as `PRESENT` if they exist *after* your most recent rebase/merge, not just anywhere in history. This prevents false positives from old commits that existed before your rebase.

**No configuration needed** - this happens automatically!

### Comparing Commits Side-by-Side

When a commit shows as `✓ PRESENT`, you can verify it's correct by comparing it to the downstream version:

1. **Navigate to a PRESENT commit** using arrow keys or j/k
2. **Press Enter** to open the comparison view
3. **Review both versions:**
   - LEFT column: Commit from downstream branch
   - RIGHT column: Commit from your current branch
4. **Scroll synchronized:** Both sides scroll together (↑/↓, j/k, g/G, PgUp/PgDn)
5. **Verify changes:** Ensure your rebased version is sound
6. **Press Esc or q** to return to the commit list

This is useful for:
- Verifying rebase didn't introduce conflicts
- Checking if additional changes were made during cherry-pick
- Ensuring the commit content is what you expect

## Getting Help

- Press `?` or `h` in the application for quick help
- See README.md for full documentation
- Check CONTRIBUTING.md for development guidelines
