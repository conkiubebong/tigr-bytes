# Troubleshooting

**A read returned 0 or an empty list.** Check `b.failed`. There was not enough data; the cursor did not move. `b.corrupt` means the bytes are malformed, so waiting for more input will not help.

**`failed` stays `True` after more data arrived.** The flags are sticky. Call `clear_error()`, after `rewind()` if you had already consumed part of the message. See [incremental parsing](buffer.md#incremental-parsing).

**The program stops on an integer read from a list.** `u32be_at` and the other list readers trap on an index past the end. Check the length first or use [Buffer](buffer.md).

**`rewind` or `patch_*` hits the wrong bytes.** A `put_*`, `compact()`, `take()` or `clear()` moved or removed the data after you saved the position. See [memory and state](buffer.md#memory-and-state).

**`from_hex` returned `[]`.** The text has an odd length or a non-hex character. There is no separate error.

**Text contains U+FFFD.** The input was not valid UTF-8. Test with `utf8_valid` first if you need to reject it; for input arriving in pieces use `utf8_valid_prefix` ([UTF-8](utf8.md#streaming-input)).
