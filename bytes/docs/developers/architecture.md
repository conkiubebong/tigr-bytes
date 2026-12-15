# Architecture

The public API is re-exported by `__init__.tg` from private files; [MODULE_MAP.md](../../MODULE_MAP.md) lists them.

## Design decisions

- **Bytes are `list[int]`**, the common currency of the Tigr modules. Every function takes and returns plain lists, so another module can adopt `tigr_bytes` without conversion.
- **Plain functions for in-place work, `Buffer` for streams.** List functions read and append without copying.
- **Reads flag instead of trapping.** Tigr has no catchable index error, and a network parser must treat short input as normal. This replaces Rust's panic on short `Buf` reads and Go's `(n, err)` returns.
- **No zero-copy `Bytes` view type.** Rust's `Bytes` gives O(1) slices through reference counting. Tigr lists have a single owner; a view that outlives its list is either rejected by the ownership checker or leaks it (measured with `--mem-stats`). Cheap slicing is done with ranged functions that read in place, and with `get_list(n)` or `xs[a:b]`, which is one memcpy (about 1.3 GB/s for a 4000-element slice of `list[int]`, 8 bytes per element).
- **Varint decoders are pairs** (`*_size_at`, `*_value_at`) rather than returning a tuple, because the Linux back end of DaoMai 0.2.4 cannot compile tuples.

## Origin

Designed from Rust [`bytes`](https://github.com/tokio-rs/bytes) 1.12.2 (MIT: `Bytes`, `BytesMut`, `Buf`, `BufMut`) and Go 1.27.4 `bytes`, `bufio` and `encoding/binary` (BSD-3-Clause). The code is written for Tigr, not translated line by line; [Build and test](build.md) describes how behaviour is compared. Upstream licences are in [LICENSE-UPSTREAM](../../LICENSE-UPSTREAM). The module is licensed under [MIT](../../LICENSE-MIT) or [Apache-2.0](../../LICENSE-APACHE).

## Related Tigr modules

These overlap with `tigr_bytes` and were not changed by it:

- `tigr_bytesutil` (`byteints`, `hexcodec`, `strbytes`): fixed-width integer readers, hex and UTF-8 conversion.
- `tigr_quic` (`varint.tg`), `tigr_protobuf`, `tigr_binformat`: their own varint code.
- `tigr_websocket` (`_utf8.tg`): UTF-8 validation; compare `utf8_valid_prefix`.
