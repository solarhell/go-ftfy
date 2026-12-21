# go-ftfy

Zero-dependency Go library for detecting and fixing Unicode mojibake (encoding mix-ups), inspired by [`rspeer/python-ftfy`](https://github.com/rspeer/python-ftfy) and [`frogscooper/ftfy-rs`](https://github.com/frogscooper/ftfy-rs).

## Features

- **Mojibake Detection**
  - `Badness(s)` / `IsBad(s)`: Faithful port of `python-ftfy` 6.x's heuristic regex across Latin-1, Windows-1252/1251/1250/1253/1254/1257, MacRoman, CP437, and C1 control ranges.
  - `IsMojibake(s)`: High-precision detector combining UTF-8 validity, lossy mojibake (`IsBad` + `U+FFFD`), and roundtrip repairability (`FixEncoding(s) != s`), avoiding false positives on valid mixed CJK/European text.
- **Mojibake Repair & Explanation**
  - `FixEncoding(s)` / `FixEncodingAndExplain(s)`: Iterative multi-layer repair across all 10 `ftfy` single-byte codecs, `utf-8-variants` (CESU-8 surrogates + Java modified UTF-8), `restore_byte_a0`, and `fix_c1_controls`.
  - `FixText(s, opts...)`: Configurable full pipeline (encoding repair, HTML entities, ANSI terminal escapes, line breaks, Latin ligatures, curly quotes, control characters).
- **Zero External Dependencies**: Pure Go standard library.

## Usage

```go
package main

import (
	"fmt"
	"github.com/solarhell/go-ftfy"
)

func main() {
	fmt.Println(ftfy.IsMojibake("Itâ€™s late ðŸ‘€")) // true
	fmt.Println(ftfy.FixEncoding("Itâ€™s late ðŸ‘€")) // It’s late 👀
	fmt.Println(ftfy.FixText("Broken&hellip; it&#x2019;s ﬂubberiﬁc!"))
}
```

## License

MIT
