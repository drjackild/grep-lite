# grep-lite

A lightweight Go clone of `ripgrep`. Just for fun.

## Usage

```bash
go run . [flags] PATTERN [PATH ...]
```

If `PATH` is omitted, searches the current directory (`.`) recursively.

### Flags

- `-i` — Case-insensitive matching
- `-.` — Include hidden files and directories

### Examples

```bash
go run . "func main"
go run . -i grep-lite .
go run . -. TODO ./src ./docs
```
