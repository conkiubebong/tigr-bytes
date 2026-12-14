# tigr-bytes

Byte buffers over `list[int]` for Tigr: a growable `Buffer` with a read cursor, big- and little-endian integers, varints, searching and UTF-8 conversion. It is the shared foundation for protocol code (HTTP, WebSocket, DNS, TLS, QUIC) that builds and parses wire bytes. Tested on Windows x64 and Linux x64.

## Install

```sh
daomai install tigr-bytes
```

## Quick start

```tigr
from bytes import Buffer, to_hex

def main() -> None:
    b = Buffer()
    b.put_u16be(5)
    b.put_str("hello")
    print(to_hex(b.to_list()))      # 000568656c6c6f

    n = b.get_u16be()
    print(b.get_str(n), b.failed)   # hello False

main()
```

Data is a `list[int]` of bytes (0 to 255). Reading past the end does not trap: it sets `b.failed`.

## Imports

| Import | Gives | Pages |
|---|---|---|
| `bytes` | `Buffer` | [Buffer](bytes/docs/buffer.md) |
| `bytes` | fixed-width integers and varints | [Integers](bytes/docs/integers.md), [Varints](bytes/docs/varints.md) |
| `bytes` | searching, comparing, splitting, hex, UTF-8 | [Searching and hex](bytes/docs/search.md), [UTF-8](bytes/docs/utf8.md) |

Full index: [bytes/docs/README.md](bytes/docs/README.md). Licence: MIT or Apache-2.0.
