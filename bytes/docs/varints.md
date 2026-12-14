# Varints

| Format | Range | Matches |
|---|---|---|
| `uvarint` | 0 to 2**63 - 1 | unsigned LEB128: protobuf, Go `binary.Uvarint` (up to 63 bits) |
| `svarint` | any `int` | zigzag: Go `binary.Varint` |
| QUIC | 0 to 2**62 - 1 | RFC 9000 section 16 |

## With Buffer

```tigr
from bytes import Buffer, to_hex

def main() -> None:
    b = Buffer()
    b.put_uvarint(300)
    b.put_svarint(-3)
    b.put_quic_varint(15293)
    print(to_hex(b.to_list()))      # ac02057bbd
    print(b.get_uvarint(), b.get_svarint(), b.get_quic_varint(), b.failed)   # 300 -3 15293 False

main()
```

## On plain lists

Writers: `push_uvarint(out, v)`, `push_svarint(out, v)`, `push_quic_varint(out, v)`, `push_quic_varint_sized(out, v, size)`.

Sizes: `uvarint_len(v)`, `svarint_len(v)`, `quic_varint_len(v)` (-1 when out of range).

Decoding is a pair of functions per format: `uvarint_size_at` and `uvarint_value_at`, `svarint_size_at` and `svarint_value_at`, `quic_varint_size_at` and `quic_varint_value_at`, all taking `(xs, i, end)`. Call the size function first:

- `n > 0`: the value takes `n` bytes; the value function is valid.
- `0`: incomplete, more input is needed.
- `n < 0`: invalid or too large, `-n` bytes were examined (not used by QUIC).

```tigr
from bytes import push_uvarint, uvarint_size_at, uvarint_value_at

def main() -> None:
    xs: list[int] = []
    push_uvarint(xs, 1)
    push_uvarint(xs, 300)
    i = 0
    while i < len(xs):
        n = uvarint_size_at(xs, i, len(xs))
        if n <= 0:
            break
        print(uvarint_value_at(xs, i, len(xs)))    # 1, then 300
        i += n

main()
```

## Limits

- `push_uvarint` and `put_uvarint` require `v >= 0`. A negative value is not rejected and appends an element that is not a byte.
- `push_quic_varint` returns `False` and appends nothing for a negative value or one of 2**62 or more. `push_quic_varint_sized` also returns `False` when the size is not 1, 2, 4 or 8 or the value does not fit it.
- `zigzag` and `unzigzag` convert between signed and zigzag-mapped values. `zigzag` traps when the magnitude is 2**62 or more; `push_svarint` covers the full range.
