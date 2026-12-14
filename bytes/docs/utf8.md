# UTF-8

| Function | Result |
|---|---|
| `str_to_bytes(s)` | UTF-8 bytes of `s` |
| `bytes_to_str(xs, start, end)` | decoded text; invalid input becomes U+FFFD |
| `utf8_valid(xs, start, end)` | `True` when the range is well-formed |
| `utf8_valid_prefix(xs, start, end)` | length of the complete valid part, for streaming input; -1 on a definite error |
| `utf8_char_len_at(xs, i, end)` | byte length of the character at `i`, or 0 if invalid or truncated |
| `utf8_encode_into(out, cp)` | append one code point; out of range or a surrogate appends U+FFFD |

`start` defaults to 0 and must not be negative; a negative `end` means `len(xs)`.

Validation rejects overlong forms, surrogates and values above U+10FFFF. `bytes_to_str` writes one U+FFFD per maximal invalid prefix, as Rust's `String::from_utf8_lossy` does (Go emits one per byte).

## Streaming input

`utf8_valid_prefix` stops before a character that more input could still complete, leaving at most 3 bytes over.

```tigr
from bytes import utf8_valid_prefix, bytes_to_str

def main() -> None:
    pending: list[int] = [65, 226, 130]      # "A" and part of the euro sign
    n = utf8_valid_prefix(pending)
    print(n, bytes_to_str(pending, 0, n))    # 1 A
    pending = pending[n:]
    pending.append(172)
    n = utf8_valid_prefix(pending)
    print(n, len(bytes_to_str(pending, 0, n)))   # 3 1
    print(utf8_valid_prefix([65, 226, 65]))  # -1

main()
```
