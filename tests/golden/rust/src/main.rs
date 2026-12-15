// Generates golden vectors for tigr_bytes from the Rust `bytes` crate 1.12.2 and std.
// Run: cargo run --release > ../rust_vectors.txt
use bytes::{Buf, BufMut, Bytes, BytesMut};

fn hx(b: &[u8]) -> String {
    if b.is_empty() {
        return "-".to_string();
    }
    b.iter().map(|x| format!("{:02x}", x)).collect()
}

fn main() {
    // One BufMut sequence covering every width; the Tigr test replays it and compares bytes.
    let mut m = BytesMut::new();
    m.put_u8(0xab);
    m.put_i8(-2);
    m.put_u16(0x1234);
    m.put_u16_le(0x1234);
    m.put_i16(-2);
    m.put_i16_le(-2);
    m.put_uint(0xabcdef, 3);
    m.put_uint_le(0xabcdef, 3);
    m.put_u32(0xdeadbeef);
    m.put_u32_le(0xdeadbeef);
    m.put_i32(-5);
    m.put_i32_le(-5);
    m.put_u64(0x0123456789abcdef);
    m.put_u64_le(0x0123456789abcdef);
    m.put_i64(-1234567890123);
    m.put_i64_le(-1234567890123);
    m.put_slice(&[1, 2, 3]);
    m.put_bytes(7, 3);
    m.put_u64(u64::MAX);
    m.put_i64(i64::MIN);
    println!("seq {}", hx(&m));
    // Reading back with Buf: results of get_* on that sequence.
    let mut b = m.clone().freeze();
    let mut out: Vec<String> = Vec::new();
    out.push(format!("{}", b.get_u8()));
    out.push(format!("{}", b.get_i8()));
    out.push(format!("{}", b.get_u16()));
    out.push(format!("{}", b.get_u16_le()));
    out.push(format!("{}", b.get_i16()));
    out.push(format!("{}", b.get_i16_le()));
    out.push(format!("{}", b.get_uint(3)));
    out.push(format!("{}", b.get_uint_le(3)));
    out.push(format!("{}", b.get_u32()));
    out.push(format!("{}", b.get_u32_le()));
    out.push(format!("{}", b.get_i32()));
    out.push(format!("{}", b.get_i32_le()));
    out.push(format!("{}", b.get_u64()));
    out.push(format!("{}", b.get_u64_le()));
    out.push(format!("{}", b.get_i64()));
    out.push(format!("{}", b.get_i64_le()));
    let s = b.split_to(3);
    out.push(hx(&s));
    out.push(format!("{}", b.remaining()));
    b.advance(3);
    out.push(format!("{}", b.get_u64()));
    out.push(format!("{}", b.get_i64()));
    out.push(format!("{}", b.remaining()));
    println!("reads {}", out.join(" "));

    // UTF-8 lossy decoding: invalid input to the replacement-character result (as UTF-8 hex).
    let pool: [u8; 24] = [0x00, 0x41, 0x7f, 0x80, 0xbf, 0xc0, 0xc1, 0xc2, 0xdf, 0xe0, 0xa0, 0xed, 0x9f, 0xa0, 0xef, 0xf0, 0x90, 0xf4, 0x8f, 0x90, 0xf5, 0xff, 0x82, 0xac];
    let mut state: u64 = 12345;
    let mut next = || {
        state = state.wrapping_mul(6364136223846793005).wrapping_add(1442695040888963407);
        (state >> 33) as usize
    };
    for _ in 0..600 {
        let n = next() % 7;
        let v: Vec<u8> = (0..n).map(|_| pool[next() % pool.len()]).collect();
        let lossy = String::from_utf8_lossy(&v).into_owned();
        println!("lossy {} {}", hx(&v), hx(lossy.as_bytes()));
    }
    // Valid multi-byte text round trip.
    for t in ["", "a", "chào", "日本語", "\u{1F600}x", "é\u{10FFFF}"] {
        println!("text {} {}", hx(t.as_bytes()), t.chars().count());
    }
    // Bytes slicing: split_off / split_to semantic on a 10-byte value.
    let mut bb = Bytes::from_static(b"0123456789");
    let head = bb.split_to(4);
    let tail = bb.split_off(3);
    println!("split {} {} {}", hx(&head), hx(&bb), hx(&tail));
}