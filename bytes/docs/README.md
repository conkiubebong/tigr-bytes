# tigr_bytes documentation

`from bytes import ...` gives everything. Bytes are a `list[int]` with values 0 to 255; Tigr's own `bytes` type is not used.

| Page | Contents |
|---|---|
| [Quick start](quick-start.md) | install, build a message, parse it back |
| [Buffer](buffer.md) | writing, reading, errors, incremental parsing, length prefixes |
| [Integers](integers.md) | fixed-width readers and writers on plain lists |
| [Varints](varints.md) | LEB128, zigzag and QUIC varints |
| [Searching and hex](search.md) | find, split, join, compare, hex text |
| [UTF-8](utf8.md) | conversion, validation, streaming input |
| [Platforms](platforms.md) | tested targets |
| [Troubleshooting](troubleshooting.md) | common surprises |
| [Architecture](developers/architecture.md) | design decisions, origin, related modules |
| [Build and test](developers/build.md) | tests, golden vectors, performance |
