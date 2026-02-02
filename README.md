# tpuf-tui

A terminal UI for browsing Turbopuffer vector database namespaces and documents.

![Demo](demo.gif)

## Install

```bash
go install github.com/ralaruri/tpuf-tui@latest
```

Or build from source:

```bash
go build -o tpuf-tui .
```

## Usage

Set your API key:

```bash
export TURBOPUFFER_API_KEY=your_key_here
# or create a .env file
```

Run:

```bash
./tpuf-tui
```

## Navigation

- `↑/↓` or `j/k` - Navigate lists
- `Enter` - Select namespace/document
- `ESC` or `q` - Go back / Quit
- `/` - Filter/search
