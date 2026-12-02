# ASCII Art

A lightweight Go command-line application that converts text into multi-line ASCII art banners, with support for multiple font styles, ANSI terminal color highlighting (for whole strings or matching substrings), and writing output to files.

## Features

- **Multiple Banner Fonts**: Built-in `standard` (default), `shadow`, and `thinkertoy` banner styles located in `banner/`.
- **Printable ASCII & Multiline Support**: Supports printable ASCII characters (codes `32`–`126`) and `\n` escape sequences for multi-line rendering.
- **Color Highlighting (`--color`)**: Colors either the entire rendered text or every occurrence (including overlapping matches) of a target substring using ANSI escape codes.
- **File Output (`--output`)**: Saves generated ASCII art directly to a specified file instead of printing to stdout.
- **Zero External Dependencies**: Built solely with the Go standard library.

## Prerequisites

- [Go](https://go.dev/) `1.25.0` or later (as declared in [`go.mod`](go.mod)).

## Installation

Clone the repository and navigate to the project directory:

```bash
git clone https://github.com/01faruq/ascii-art.git
cd ascii-art
```

You can run the tool directly with `go run .` or compile a binary:

```bash
go build -o ascii-art .
```

## Usage

```bash
go run . [OPTIONS] [SUBSTRING] <TEXT> [BANNER]
```

> **Note:** Flags (`--color=<color>` and `--output=<filename>`) must be placed **before** positional arguments. Multiple flags can appear in any order before the positional arguments.

### 1. Basic Usage (Default `standard` Banner)

```bash
go run . "Hello"
```

Output:

```text
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
```

### 2. Selecting a Banner Style

Pass `standard`, `shadow`, or `thinkertoy` as the banner argument:

```bash
go run . "Hi" shadow
```

```text
            
_|    _| _| 
_|    _|    
_|_|_|_| _| 
_|    _| _| 
_|    _| _| 
            
            
```

```bash
go run . "Go" thinkertoy
```

```text
          
 o-o      
o         
|  -o o-o 
o   | | | 
 o-o  o-o 
          
          
```

### 3. Multiline Text

Use `\n` inside the input string to render multiple lines of ASCII art:

```bash
go run . "Hello\nWorld"
```

### 4. Coloring Output (`--color`)

Use `--color=<color>` to apply ANSI foreground colors:

- **Color the entire text**:

  ```bash
  go run . --color=cyan "Hello"
  go run . --color=green "Hello" shadow
  ```

- **Color a specific substring** (colors all occurrences of `<SUBSTRING>` in `<TEXT>`):

  ```bash
  go run . --color=red "ell" "Hello"
  go run . --color=yellow "o" "hello" standard
  ```

#### Supported Colors

Color names are lowercase and map to standard ANSI foreground codes (`\033[0m` reset):

| Color     | ANSI Code  |
| --------- | ---------- |
| `black`   | `\033[30m` |
| `red`     | `\033[31m` |
| `green`   | `\033[32m` |
| `yellow`  | `\033[33m` |
| `blue`    | `\033[34m` |
| `magenta` | `\033[35m` |
| `cyan`    | `\033[36m` |
| `white`   | `\033[37m` |

### 5. Saving to a File (`--output`)

Use `--output=<filename>` to write the rendered ASCII art to a file (`0644` permissions):

```bash
go run . --output=banner.txt "hello"
```

Flags can also be combined:

```bash
go run . --output=file.txt --color=red "o" "hello" standard
```

> **Note:** Combining `--color` with `--output` writes the raw ANSI escape sequences into the output file.

## Argument Parsing Rules

`ParseArgs` in [`helperFunctions/parser.go`](helperFunctions/parser.go) interprets positional arguments (after leading `--color=` / `--output=` flags) by count:

| Positional Args | Interpretation |
| --------------- | -------------- |
| `1` arg         | `<TEXT>` (unless the single argument is a banner name) |
| `2` args        | `<TEXT> <BANNER>` if the 2nd arg is `standard`, `shadow`, or `thinkertoy`; otherwise `<SUBSTRING> <TEXT>` |
| `3` args        | `<SUBSTRING> <TEXT> <BANNER>` (3rd arg must be a valid banner name) |

## Project Structure

```text
ascii-art/
├── main.go                           # CLI entry point (parses args, loads banner, renders/writes output)
├── go.mod                            # Go module definition (ascii-art, go 1.25.0)
├── banner/
│   ├── standard.txt                  # Standard 8-line ASCII banner font (ASCII 32–126)
│   ├── shadow.txt                    # Shadow 8-line ASCII banner font (ASCII 32–126)
│   └── thinkertoy.txt                # Thinkertoy 8-line ASCII banner font (ASCII 32–126)
├── helperFunctions/                  # Package `functions`
│   ├── parser.go                     # CLI flag/argument parsing (`ParseArgs`, `IsBannerFile`, `Config`)
│   ├── loadBanner.go                 # Banner file loader (`LoadBanner`, normalizes `\r\n` to `\n`)
│   ├── GenerateASCII.go              # Core ASCII art generator (`GenerateASCII`, `ASCIIInput`)
│   ├── color.go                      # ANSI color map and substring matcher (`FindMatches`)
│   ├── parser_test.go                # Unit tests for `IsBannerFile`
│   └── color_test.go                 # Unit tests for `FindMatches`
├── testing/
│   └── test.go                       # Standalone color experiment script
├── banner.txt                        # Sample plain ASCII output file
├── file.txt                          # Sample colored ASCII output file
└── Result.txt                        # Reference/scratch banner output data
```

## Running Tests

Run the unit tests in `helperFunctions` with:

```bash
go test -v ./...
```

Existing tests cover:
- `TestIsBannerFile` ([`helperFunctions/parser_test.go`](helperFunctions/parser_test.go)): validates banner name recognition (`standard`, `shadow`, `thinkertoy`, and invalid names).
- `TestFindMatches` ([`helperFunctions/color_test.go`](helperFunctions/color_test.go)): validates substring match indexing, including empty substrings, overlapping matches, substrings longer than text, and non-matching substrings.

## Validation & Error Behavior

The CLI exits with an error message when:
- No arguments or an invalid number/order of positional arguments are supplied (prints usage).
- `--color=` or `--output=` is given an empty value (`missing color value` / `missing output value`).
- An unsupported color name is passed to `--color=`.
- Input text contains characters outside printable ASCII (`32`–`126`).
- A banner file cannot be read from `banner/`.
