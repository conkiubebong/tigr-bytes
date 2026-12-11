# tigr-bytes

Byte buffers over `list[int]`: a growable `Buffer` with a read cursor, big- and little-endian integers, varints, searching and UTF-8 conversion. It is the shared foundation for protocol code (HTTP, WebSocket, DNS, TLS, QUIC) that builds and parses wire bytes.

## Install

```sh
daomai install tigr-bytes
```

## Import

```python
from bytes import Buffer, find, to_hex

b = Buffer()
b.put_u16be(0)                  # length prefix, patched below
at = b.end() - 2
b.put_str("hello")
b.patch_u16be(at, b.end() - at - 2)
print(to_hex(b.to_list()))      # 000568656c6c6f

r = Buffer()
r.put_slice([0, 5, 104, 101, 108, 108, 111])
n = r.get_u16be()
body = r.get_list(n)
print(n, find(body, [108, 108]), r.failed)   # 5 2 False
```

The import name is `bytes`. It shadows nothing you need: Tigr's own `bytes` type is not used by this ecosystem (bytes are `list[int]`, values 0 to 255).

## Design

- **Bytes are `list[int]`**, the currency of the ecosystem. Every function takes and returns plain lists, so any module can adopt `tigr-bytes` without conversion.
- **Plain functions for in-place work, `Buffer` for streams.** `u32be_at(xs, i)`, `find(xs, needle, start, end)` and `push_u16be(out, v)` read and append without copying and work on any list. `Buffer` combines Rust's `BytesMut` with the `Buf` and `BufMut` traits and Go's `bytes.Buffer`: appends go to the end, reads move a cursor, so consuming bytes never shifts the list. The consumed prefix is dropped automatically once it is large (64 KiB and at least half of the data) or when the reader catches up.
- **Reads do not trap, they flag.** Reading past the end returns 0 (or an empty list), leaves the cursor in place and sets `failed`; malformed data (an overlong varint) also sets `corrupt`. Tigr has no catchable index error, and a network parser must treat short input as normal, so a parser reads a whole message and checks `failed` once. For incremental parsing: `m = b.mark()`, read, and on `failed` do `b.rewind(m)` and `b.clear_error()`, then wait for more input. This replaces Rust's panic on short `Buf` reads and Go's `(n, err)` returns, which would both fight Tigr.
- **No zero-copy `Bytes` view type.** Rust's `Bytes` gives O(1) slices through reference counting. Tigr lists have a single owner; a view that outlives its list is either rejected by the ownership checker or leaks it (measured with `--mem-stats`). Cheap slicing is therefore done with ranged functions that read in place (`find(xs, needle, start, end)`, `u32be_at(xs, i)`, `bytes_to_str(xs, start, end)`) and `get_list(n)`/`xs[a:b]`, which is one memcpy (about 1.3 GB/s for a 4000-element slice of `list[int]`, 8 bytes per element).
- **Length prefixes**: `end()` returns the absolute index of the write end and `patch_*` overwrites earlier bytes, so a length can be written after its body (TLS, DNS, QUIC).
- **u64**: values that do not fit Tigr's signed `int` use the fixed-width `u64` type (`get_u64be`, `put_u64be`, `u64be_at`). The `i64` readers and writers use `int` and two's complement.
- **Varints**: unsigned LEB128 (protobuf, Go `binary.Uvarint`, up to 63 bits), zigzag signed (Go `binary.Varint`, full int range) and QUIC (RFC 9000, below 2**62). A decoder is a pair: `*_size_at(xs, i, end)` returns the byte count (`0` incomplete, negative invalid) and `*_value_at(xs, i, end)` returns the value. There is no tuple return because the Linux back end of DaoMai 0.2.4 cannot compile tuples.
- **UTF-8**: `str_to_bytes`, `bytes_to_str` (invalid input becomes one U+FFFD per maximal invalid prefix, as Rust's `from_utf8_lossy`), `utf8_valid`, and `utf8_valid_prefix` for streaming text frames.

## API

Integer functions take `xs: list[int]` and an index; `push_*` append to a list; `set_*` overwrite in place. Names end in `be` or `le` for byte order. Widths: `u8`, `u16`, `u24`, `u32`, `u64` (as `u64`), `i8`, `i16`, `i32`, `i64` (as `int`).

| Area | Functions |
| --- | --- |
| Read | `u16be_at`, `u16le_at`, `u24be_at`, `u24le_at`, `u32be_at`, `u32le_at`, `u64be_at`, `u64le_at`, `i8_at`, `i16be_at`, `i16le_at`, `i32be_at`, `i32le_at`, `i64be_at`, `i64le_at` |
| Write | `push_u8`, `push_u16be/le`, `push_u24be/le`, `push_u32be/le`, `push_u64be/le`, `push_i64be/le`; `set_u8`, `set_u16be/le`, `set_u24be`, `set_u32be/le` |
| Varint | `uvarint_len`, `push_uvarint`, `uvarint_size_at`, `uvarint_value_at`, `zigzag`, `unzigzag`, `push_svarint`, `svarint_len`, `svarint_size_at`, `svarint_value_at`, `quic_varint_len`, `push_quic_varint`, `push_quic_varint_sized`, `quic_varint_size_at`, `quic_varint_value_at` |
| Search | `find_byte`, `rfind_byte`, `count_byte`, `matches_at`, `find`, `rfind`, `count`, `starts_with`, `ends_with`, `compare`, `equal_ct`, `equal_fold_ascii`, `lower_ascii`, `trim_space`, `split`, `join` |
| Text | `str_to_bytes`, `bytes_to_str`, `utf8_valid`, `utf8_valid_prefix`, `utf8_char_len_at`, `utf8_encode_into`, `to_hex`, `from_hex` |
| Buffer | `Buffer()`, `buffer_from_list(xs)`, `buffer_from_str(s)` |

`Buffer` methods:

- state: `remaining`, `is_empty`, `has(n)`, `end`, `mark`, `rewind`, `clear_error`, `clear`, `compact`, `truncate(n)`, `to_list`, `take`; fields `failed`, `corrupt`, `data`, `pos`
- write: `put_u8`, `put_u16be/le`, `put_u24be/le`, `put_u32be/le`, `put_u64be/le`, `put_i64be/le`, `put_uvarint`, `put_svarint`, `put_quic_varint`, `put_quic_varint_sized`, `put_slice`, `put_range`, `put_repeat`, `put_str`, `put_buffer`, `patch_u8`, `patch_u16be/le`, `patch_u24be`, `patch_u32be/le`
- read: `skip`, `peek_at`, `get_u8`, `get_i8`, `get_u16be/le`, `get_i16be/le`, `get_u24be/le`, `get_u32be/le`, `get_i32be/le`, `get_u64be/le`, `get_i64be/le`, `get_uvarint`, `get_svarint`, `get_quic_varint`, `get_list(n)`, `peek_list(n)`, `get_str(n)`, `find`, `find_byte`, `starts_with`, `get_until(delim)`, `get_line`

Ranges are half-open. `put_*` masks values to the width, so a negative `int` writes its two's complement. `put_slice` does not validate that each element is 0 to 255.

`mark()` positions and absolute indexes from `end()` stay valid until the next `put_*` that compacts (only when 64 KiB or more is consumed) or `compact()`.

## Correctness

Known-answer tests compare against output of the original libraries, not hand-written expectations:

- Go 1.27.4 `encoding/binary` (`PutUvarint`, `PutVarint`, `Uvarint`/`Varint` on broken input, `BigEndian`/`LittleEndian` Put*), `bytes` (`Index`, `LastIndex`, `Count`, `Compare`, `HasPrefix`, `HasSuffix`, `Split`, `IndexByte`, `LastIndexByte`, `EqualFold`) and `unicode/utf8.Valid` on 250 + 60 + 400 generated inputs (`tests/golden/go/gen.go`).
- Rust `bytes` 1.12.2: a `BufMut` sequence of every width and the `Buf` reads back, `split_to`/`split_off`, and `String::from_utf8_lossy` on 600 generated byte strings (`tests/golden/rust`).
- RFC 9000 appendix A.1 QUIC varint examples.

Regenerate the vectors with `go run gen.go` in `tests/golden/go` and `cargo run --release` in `tests/golden/rust` (output files `go_vectors.txt` and `rust_vectors.txt`).

## Test

```sh
powershell -NoProfile -File tests/run_tests.ps1     # set DAOMAI if daomai is not on PATH
```

Result with DaoMai 0.2.4: 74 unit checks and 3303 known-answer checks pass in `daomai run` and as native Windows x64 builds; the same two programs, cross-built with `--target linux-x64`, pass in Debian under WSL (x86_64).

## Performance

DaoMai 0.2.4, `daomai build --release`, Windows x64 (`tests/bench.tg`). One element of `list[int]` is 8 bytes of memory; MB/s counts payload bytes.

| Operation | Throughput |
| --- | --- |
| `u32be_at` on a plain list | about 580 MB/s |
| `Buffer.get_u32be` | about 210 MB/s |
| `Buffer.put_u32be` | about 190 MB/s |
| `Buffer.put_u8` / `get_u8` | about 67 / 130 MB/s |
| `put_slice` / `get_list` of 1500 bytes | about 315 / 167 MB/s |
| `find_byte`, `count_byte`, `find` of a rare-first-byte needle (4 MB) | about 1 GB/s |
| `find` of an 8-byte needle that shares a long prefix with the data | about 66 MB/s |
| `Buffer.get_line` on 19-byte lines | about 65 MB/s |
| `push_uvarint` / `uvarint_at` | about 90 / 40 MB/s |
| `str_to_bytes` / `bytes_to_str` ASCII | about 46 / 33 MB/s |
| `utf8_valid` ASCII | about 580 MB/s |

## Overlaps with other modules (not changed here)

- `tigr-bytesutil` (`byteints`, `hexcodec`, `strbytes`): fixed-width integer readers, hex and UTF-8 conversion. `tigr-bytes` covers the same ground with a complete, tested set; `bytesutil` stays as it is.
- `tigr-quic` `varint.tg`, `tigr-protobuf`, `tigr-binformat`: their own varint code; the functions here return the same results (checked against RFC 9000 and Go).
- `tigr-websocket` `_utf8.tg`: UTF-8 validation; see `utf8_valid_prefix`.
- `tigr-io` is an empty repository.

## Origin

Designed from Rust [`bytes`](https://github.com/tokio-rs/bytes) 1.12.2 (MIT: `Bytes`, `BytesMut`, `Buf`, `BufMut`) and Go 1.27.4 `bytes`, `bufio` and `encoding/binary` (BSD-3-Clause). The behavior is verified against those libraries as described in Correctness; the code is written for Tigr, not translated line by line. Upstream licenses are in `LICENSE-UPSTREAM`. Licensed under MIT or Apache-2.0 (`LICENSE-MIT`, `LICENSE-APACHE`).