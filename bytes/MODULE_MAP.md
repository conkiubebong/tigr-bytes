# tigr_bytes module map

Import name: `bytes`. Paths in the table are relative to this folder (`bytes/`); user documentation is in `docs/`. Dependencies: none. Targets: windows-x64 and linux-x64 (tests run natively on both).

| File | Responsibility | Public names |
| --- | --- | --- |
| `__init__.tg` | re-exports the public API | everything below |
| `_buffer.tg` | growable buffer with read cursor and sticky errors | `Buffer`, `buffer_from_list`, `buffer_from_str` |
| `_ints.tg` | fixed-width integers on lists | `u16be_at` ... `i64le_at`, `push_*`, `set_*` |
| `_varint.tg` | uvarint, zigzag svarint, QUIC varint | `*_varint*`, `zigzag`, `unzigzag` |
| `_search.tg` | searching, comparing, splitting, hex | `find`, `rfind`, `split`, `compare`, `to_hex`, `from_hex` ... |
| `_utf8.tg` | UTF-8 encode, decode, validate | `str_to_bytes`, `bytes_to_str`, `utf8_valid`, `utf8_valid_prefix` |

Internal imports: `_buffer` uses `_ints`, `_varint`, `_search`, `_utf8`. Files with a leading underscore are private; import from `bytes`.

Tests: `tests/test_unit.tg`, `tests/test_golden.tg` (vectors in `tests/golden/`), runner `tests/run_tests.ps1`, benchmark `tests/benchmarks/bench.tg` (paths from the repository root).