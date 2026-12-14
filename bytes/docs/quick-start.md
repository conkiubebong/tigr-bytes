# Quick start

```sh
daomai install tigr-bytes
```

This program writes a message whose 2-byte length is patched in after the body, then parses bytes received from elsewhere.

```tigr
from bytes import Buffer, find, to_hex

def main() -> None:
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

main()
```

Next: [Buffer](buffer.md) for error handling and incremental parsing, [Integers](integers.md) if you work on plain lists.
