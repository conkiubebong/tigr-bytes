// Generates golden vectors for tigr-bytes from the Go standard library.
// Run: go run gen.go > ../go_vectors.txt   (Go 1.27.4 was used for the checked-in file)
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"unicode/utf8"
)

func hx(b []byte) string {
	if len(b) == 0 {
		return "-"
	}
	return fmt.Sprintf("%x", b)
}

func main() {
	uvals := []uint64{0, 1, 2, 63, 64, 127, 128, 129, 255, 256, 300, 16383, 16384, 65535, 65536, 2097151, 2097152,
		1<<28 - 1, 1 << 28, 1<<32 - 1, 1 << 32, 1<<35 + 12345, 1<<42 + 7, 1<<56 - 1, 1 << 56, 1<<62 - 1, 1 << 62, math.MaxInt64}
	buf := make([]byte, binary.MaxVarintLen64)
	for _, v := range uvals {
		n := binary.PutUvarint(buf, v)
		fmt.Printf("uv %d %s\n", v, hx(buf[:n]))
	}
	svals := []int64{0, 1, -1, 2, -2, 63, -64, 64, -65, 127, -128, 300, -300, 1 << 31, -(1 << 31), 1<<40 + 3, -(1 << 40) - 3,
		1<<62 - 1, -(1 << 62), math.MaxInt64, math.MinInt64, math.MaxInt64 - 1, math.MinInt64 + 1}
	for _, v := range svals {
		n := binary.PutVarint(buf, v)
		fmt.Printf("sv %d %s\n", v, hx(buf[:n]))
	}
	// Decoder results on broken input: n == 0 (short) or n < 0 (overflow).
	for _, h := range [][]byte{{}, {0x80}, {0xff, 0xff}, {0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80},
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}, {0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f}} {
		_, n := binary.Uvarint(h)
		fmt.Printf("uvbad %s %d\n", hx(h), n)
		_, m := binary.Varint(h)
		fmt.Printf("svbad %s %d\n", hx(h), m)
	}
	// Fixed width, both orders.
	u16 := []uint16{0, 1, 0x1234, 0x8000, 0xffff, 0x00ff, 0xff00}
	for _, v := range u16 {
		var b [2]byte
		binary.BigEndian.PutUint16(b[:], v)
		var l [2]byte
		binary.LittleEndian.PutUint16(l[:], v)
		fmt.Printf("u16 %d %s %s\n", v, hx(b[:]), hx(l[:]))
	}
	u32 := []uint32{0, 1, 0x12345678, 0x80000000, 0xffffffff, 0x000000ff, 0xff000000, 0xdeadbeef}
	for _, v := range u32 {
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], v)
		var l [4]byte
		binary.LittleEndian.PutUint32(l[:], v)
		fmt.Printf("u32 %d %s %s\n", v, hx(b[:]), hx(l[:]))
	}
	u64 := []uint64{0, 1, 0x0123456789abcdef, 0x8000000000000000, math.MaxUint64, 0xff, 0xff00000000000000, math.MaxInt64}
	for _, v := range u64 {
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], v)
		var l [8]byte
		binary.LittleEndian.PutUint64(l[:], v)
		fmt.Printf("u64 %d %s %s\n", v, hx(b[:]), hx(l[:]))
	}
	// Byte searching and comparison on a small alphabet so matches are common.
	r := rand.New(rand.NewSource(7))
	gen := func(maxLen, alpha int) []byte {
		n := r.Intn(maxLen + 1)
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(r.Intn(alpha))
		}
		return b
	}
	for i := 0; i < 250; i++ {
		h := gen(14, 3)
		n := gen(4, 3)
		parts := bytes.Split(h, n)
		var ps []string
		for _, p := range parts {
			ps = append(ps, hx(p))
		}
		fmt.Printf("find %s %s %d %d %d %d %t %t %s\n", hx(h), hx(n), bytes.Index(h, n), bytes.LastIndex(h, n), bytes.Count(h, n),
			bytes.Compare(h, n), bytes.HasPrefix(h, n), bytes.HasSuffix(h, n), strings.Join(ps, ","))
	}
	for i := 0; i < 60; i++ {
		h := gen(10, 4)
		if len(h) == 0 {
			continue
		}
		b := byte(r.Intn(4))
		fmt.Printf("byte %s %d %d %d %d\n", hx(h), b, bytes.IndexByte(h, b), bytes.LastIndexByte(h, b), bytes.Count(h, []byte{b}))
	}
	for i := 0; i < 80; i++ {
		a := []byte(strings.ToLower(strings.Repeat("aBcD", 1)[:r.Intn(5)]))
		_ = a
	}
	folds := [][2]string{{"Content-Length", "content-length"}, {"HOST", "host"}, {"abc", "abd"}, {"", ""}, {"Zz", "zZ"}, {"a", "ab"}}
	for _, p := range folds {
		fmt.Printf("fold %s %s %t\n", hx([]byte(p[0])), hx([]byte(p[1])), bytes.EqualFold([]byte(p[0]), []byte(p[1])))
	}
	// UTF-8 validity on random byte strings drawn from interesting bytes.
	pool := []byte{0x00, 0x41, 0x7f, 0x80, 0xbf, 0xc0, 0xc1, 0xc2, 0xdf, 0xe0, 0xa0, 0xed, 0x9f, 0xa0, 0xef, 0xf0, 0x90, 0xf4, 0x8f, 0x90, 0xf5, 0xff, 0x82, 0xac}
	for i := 0; i < 400; i++ {
		n := r.Intn(6)
		b := make([]byte, n)
		for j := range b {
			b[j] = pool[r.Intn(len(pool))]
		}
		fmt.Printf("utf8 %s %t\n", hx(b), utf8.Valid(b))
	}
}