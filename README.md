# ascii-art

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![Reboot01](https://img.shields.io/badge/Reboot01-Go%20track-111111)

A command-line tool written in Go. It turns text into big ASCII-art letters using a banner font file.

```
$ go run . "Hi!"
 _    _   _   _  
| |  | | (_) | | 
| |__| |  _  | | 
|  __  | | | | | 
| |  | | | | |_| 
|_|  |_| |_| (_) 
```

## Usage

```bash
go run . "<text>"
```

- Handles letters, numbers, spaces and symbols (printable ASCII, 32 to 126).
- `\n` in the text starts a new line of art.
- The text can be up to 50 characters. Wrong arguments or unsupported characters print a clear error.

## How it works

1. `banner.go` reads `standard.txt`. Every character takes 8 lines plus a blank line, in ASCII order, so the program can find any character's art from its code.
2. `render.go` goes through the input one line at a time and joins the 8 rows of each character side by side.
3. `main.go` checks the arguments and prints the result.

## Project structure

```
ascii-art/
├── main.go        reads the arguments, prints the result
├── banner.go      loads the banner file
├── render.go      builds the ASCII art
└── standard.txt   banner font
```

## Author

**Naser Alrayes**, built at [Reboot01](https://reboot01.com) in Bahrain, part of the 01 Edu curriculum.

Next steps in this series: [ascii-art-web](https://github.com/NaserAlrayes/ascii-art-web), [ascii-art-web-stylize](https://github.com/NaserAlrayes/ascii-art-web-stylize), [ascii-art-web-docker](https://github.com/NaserAlrayes/ascii-art-web-docker).
