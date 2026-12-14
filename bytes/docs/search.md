# Searching, comparing and hex

All functions work on `list[int]`. Ranges are half-open `[start, end)`; a negative `end` means `len(xs)`, and `start` and `end` are clamped, so a bad range finds nothing. They read in place; a slice `xs[a:b]` would copy.

| Function | Result |
|---|---|
| `find_byte(xs, b, start, end)`, `rfind_byte(...)` | first or last index of byte `b`, or -1 |
| `count_byte(xs, b, start, end)` | number of bytes equal to `b` |
| `find(xs, needle, start, end)`, `rfind(...)` | first or last index of `needle`, or -1 |
| `count(xs, needle)` | non-overlapping occurrences; `len(xs) + 1` for an empty needle |
| `matches_at(xs, i, needle)` | `needle` starts at `i` |
| `starts_with(xs, p)`, `ends_with(xs, s)` | prefix and suffix tests |
| `compare(a, b)` | lexicographic -1, 0 or 1 |
| `equal_ct(a, b)` | equality with running time depending on the lengths only (best effort) |
| `equal_fold_ascii(a, b)` | equality ignoring ASCII case |
| `lower_ascii(xs)` | copy with `A-Z` lowered |
| `trim_space(xs)` | copy without leading and trailing space, tab, CR, LF |
| `split(xs, sep)` | parts around `sep`; an empty `sep` splits into single bytes |
| `join(parts, sep)` | parts joined with `sep` |
| `to_hex(xs)` | lowercase hex text |
| `from_hex(s)` | bytes of hex text in either case; `[]` for odd length or a bad digit |

```tigr
from bytes import str_to_bytes, bytes_to_str, find, split, trim_space, equal_fold_ascii, to_hex, from_hex

def main() -> None:
    head = str_to_bytes("Host: example.com\r\nAccept: */*")
    for line in split(head, [13, 10]):
        colon = find(line, [58])
        name = line[:colon]
        value = trim_space(line[colon + 1:])
        print(bytes_to_str(name), equal_fold_ascii(name, str_to_bytes("host")), bytes_to_str(value))
    print(to_hex(from_hex("ABcd")))     # abcd

main()
```

It prints `Host True example.com`, then `Accept False */*`, then `abcd`.

`equal_ct` has no data-dependent branch, but Tigr gives no hard constant-time guarantee from the compiler.
