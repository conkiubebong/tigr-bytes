# Integers on plain lists

These functions work on any `list[int]` without a `Buffer` and without copying.

| Kind | Functions |
|---|---|
| Read unsigned | `u16be_at`, `u16le_at`, `u24be_at`, `u24le_at`, `u32be_at`, `u32le_at`, `u64be_at`, `u64le_at` |
| Read signed | `i8_at`, `i16be_at`, `i16le_at`, `i32be_at`, `i32le_at`, `i64be_at`, `i64le_at` |
| Append | `push_u8`, `push_u16be`, `push_u16le`, `push_u24be`, `push_u24le`, `push_u32be`, `push_u32le`, `push_u64be`, `push_u64le`, `push_i64be`, `push_i64le` |
| Overwrite | `set_u8`, `set_u16be`, `set_u16le`, `set_u24be`, `set_u32be`, `set_u32le` |

- `be` is big-endian, `le` little-endian.
- Readers take `(xs, i)`. An index past the end of the list traps like any list index. When the input may be short, check `len(xs)` first or use [Buffer](buffer.md).
- `push_*` takes `(out, v)` and `set_*` takes `(xs, i, v)`. Values are masked to the width.
- 64-bit unsigned values use the fixed-width type `u64` because they may not fit the signed `int`. `i64` functions use `int`, two's complement.

```tigr
from bytes import push_u16be, push_u32le, push_i64be, set_u16be, u16be_at, u32le_at, i64be_at, to_hex

def main() -> None:
    out: list[int] = []
    push_u16be(out, 0)
    push_u32le(out, 0x01020304)
    set_u16be(out, 0, 4)
    print(to_hex(out))                              # 000404030201
    print(u16be_at(out, 0), u32le_at(out, 2))       # 4 16909060

    wide: list[int] = []
    push_i64be(wide, -2)
    print(i64be_at(wide, 0))                        # -2

main()
```
