# type-righter

A terminal typing practice app built with Go + Bubble Tea.

It shows a prompt, tracks your typing in real time, and gives immediate visual feedback:

- correct characters are highlighted in green
- incorrect characters are highlighted in red + underlined
- remaining characters are shown in a faint style

## Features

- Random prompt selection from a built-in list on startup
- Optional custom prompt via CLI flag or file
- Live stats:
  - Words per minute (WPM)
  - Accuracy
- Keyboard controls for fixing mistakes and restarting after completion
- Full-screen terminal rendering (alternate screen)

## Requirements

- Go `1.26.2` (see `go.mod`)
- A real interactive terminal (TTY)

## Run

```bash
go run ./cmd/type-righter
```

## Custom prompts

Use inline text:

```bash
go run ./cmd/type-righter --prompt "Practice makes progress."
```

Use a file:

```bash
go run ./cmd/type-righter --prompt-file ./prompt.txt
```

You can also set:

```bash
TYPE_RIGHTER_PROMPT_FILE=./prompt.txt go run ./cmd/type-righter
```

Prompt source priority:

1. `--prompt`
2. `--prompt-file`
3. `TYPE_RIGHTER_PROMPT_FILE`
4. built-in random prompt list

## Controls

- Type normally to enter characters
- `backspace` to delete your last character
- `ctrl+r` to restart with a new random prompt (after finishing)
- `esc` / `ctrl+c` to quit
- `enter` to quit when finished

## Verify

```bash
go test ./...
```

Note: there are currently no `_test.go` files, so this command is mainly used as a full compile/build check.
