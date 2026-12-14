# Buffer

`Buffer` holds one `list[int]`. `put_*` appends at the end; `get_*` consumes from the front by moving a cursor, so reading never shifts the list. It plays the part of Rust's `BytesMut` with the `Buf` and `BufMut` traits, and of Go's `bytes.Buffer`.

## Create

| Call | Result |
|---|---|
| `Buffer()` | empty buffer |
| `buffer_from_list(xs)` | buffer whose unread bytes are `xs`; the list is adopted, not copied, so do not use `xs` separately afterwards |
| `buffer_from_str(s)` | buffer holding the UTF-8 bytes of `s` |

## Write

- integers: `put_u8`, `put_u16be`, `put_u16le`, `put_u24be`, `put_u24le`, `put_u32be`, `put_u32le`, `put_u64be`, `put_u64le`, `put_i64be`, `put_i64le`
- varints: `put_uvarint`, `put_svarint`, `put_quic_varint`, `put_quic_varint_sized` (see [Varints](varints.md))
- data: `put_slice(xs)`, `put_range(xs, start, end)` (Tigr slice `xs[start:end]`), `put_repeat(b, n)`, `put_str(s)`, `put_buffer(other)` (copies the unread bytes of `other` without consuming them)

`put_u*` masks the value to the width, so a negative `int` writes its two's complement (use this for signed 8, 16 and 32-bit fields). `put_u64be` and `put_u64le` take a `u64`. `put_slice` and `put_range` do not check that each element is 0 to 255.

## Read

- `get_u8`, `get_i8`, `get_u16be`, `get_u16le`, `get_i16be`, `get_i16le`, `get_u24be`, `get_u24le`, `get_u32be`, `get_u32le`, `get_i32be`, `get_i32le`
- `get_u64be`, `get_u64le` (return `u64`), `get_i64be`, `get_i64le` (return `int`)
- `get_uvarint`, `get_svarint`, `get_quic_varint`
- `get_list(n)` consumes `n` bytes as a new list; `peek_list(n)` does not consume them; `get_str(n)` decodes them as UTF-8
- `get_until(delim)` returns the bytes before `delim` and consumes the delimiter too
- `get_line()` returns one line without its LF, or CR LF
- `skip(n)` consumes without reading
- `peek_at(offset)` returns the unread byte at `offset`, or -1 when out of range
- `find(needle)`, `find_byte(b)` return an offset from the cursor, or -1; `starts_with(prefix)` checks the unread bytes

## Errors

A read that runs past the end returns 0 (or an empty list or string), leaves the cursor where it was and sets `failed`. Malformed data, such as an overlong `uvarint`, also sets `corrupt`. The flags stay set until `clear_error()` or `clear()`, so a parser can read a whole message and check once. Later reads still work while the flags are set.

## Incremental parsing

Save the position with `mark()`. When `failed` is set, `rewind()` to it, `clear_error()` and wait for more input.

```tigr
from bytes import Buffer

def try_read(b: Buffer) -> str:
    m = b.mark()
    n = b.get_u16be()
    body = b.get_str(n)
    if b.failed:
        b.rewind(m)
        b.clear_error()
        return "(need more)"
    return body

def main() -> None:
    b = Buffer()
    b.put_slice([0, 5, 104, 101])
    print(try_read(b))          # (need more)
    b.put_slice([108, 108, 111])
    print(try_read(b))          # hello

main()
```

Rewind before the next `put_*`, as above: an append may drop consumed bytes (see [memory and state](#memory-and-state)), which makes an older mark wrong.

## Length prefixes

`end()` is the absolute index one past the last written byte. `patch_u8`, `patch_u16be`, `patch_u16le`, `patch_u24be`, `patch_u32be` and `patch_u32le` overwrite at such an index.

```tigr
from bytes import Buffer, to_hex

def main() -> None:
    b = Buffer()
    b.put_u24be(0)
    at = b.end() - 3
    b.put_str("abc")
    b.patch_u24be(at, b.end() - at - 3)
    print(to_hex(b.to_list()))      # 000003616263

main()
```

Take the index after writing the placeholder, as above, and do not read from the buffer between the placeholder and the patch.

## Memory and state

`data` and `pos` hold the list and the cursor; `data[pos:]` is unread. A `put_*` first drops consumed bytes when the reader has caught up, or when at least 65536 bytes are consumed and they are at least half of the data. Marks and absolute indexes taken before that are no longer valid. Reads alone never compact.

| Method | Effect |
|---|---|
| `remaining()`, `is_empty()`, `has(n)` | unread size checks; none sets `failed` |
| `compact()` | drop consumed bytes now |
| `truncate(n)` | keep only the first `n` unread bytes |
| `to_list()` | copy of the unread bytes |
| `take()` | return the unread bytes and empty the buffer; no copy when nothing was consumed |
| `clear()` | drop data and errors |
