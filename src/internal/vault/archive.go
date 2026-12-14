package vault

// A narrow 7z profile. One uncompressed solid AES stream, a fixed-size
// index as its first member, and an encrypted FilesInfo header. Rebuild
// both headers from the bounded index on read instead of interpreting
// arbitrary coder graphs, sizes or extraction paths supplied by media.
import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const indexSize = 64 << 10
const rounds = 19

var invalidArchive = errors.New("wrong passphrase or invalid Ghost archive")

type member struct {
	Name   string
	Size   int64
	CRC    uint32
	SHA256 string
}
type index struct {
	Version                      int
	Repo, ID, Parent, When, Kind string
	Files                        []member
}
type header []byte

func (h *header) add(b ...byte) { *h = append(*h, b...) }
func (h *header) crc(v uint32)  { *h = binary.LittleEndian.AppendUint32(*h, v) }

// 7z NUMBER, using its fixed 64-bit representation for large sizes.
func (h *header) n(v int64) {
	if v < 128 {
		h.add(byte(v))
		return
	}
	h.add(255)
	*h = binary.LittleEndian.AppendUint64(*h, uint64(v))
}
func wide(s string) []byte {
	var b []byte
	for _, r := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, r)
	}
	return b
}
func archiveKey(password string, salt []byte) cipher.Block {
	h := sha256.New()
	chunk := append(append([]byte{}, salt...), wide(password)...)
	chunk = append(chunk, make([]byte, 8)...)
	for i := 0; i < 1<<rounds; i++ {
		binary.LittleEndian.PutUint64(chunk[len(chunk)-8:], uint64(i))
		h.Write(chunk)
	}
	clear(chunk)
	block, _ := aes.NewCipher(h.Sum(nil))
	return block
}
func padded(n int64) int64 { return (n + 15) &^ 15 }
func streams(off, size int64, salt, iv []byte, files []member) header {
	var h header
	h.add(6)
	h.n(off)
	h.add(1, 9)
	h.n(padded(size))
	h.add(0)
	h.add(7, 11, 1, 0, 1, 0x24, 6, 0xf1, 7, 1, 34, 0xc0|rounds, 0xff)
	h.add(salt...)
	h.add(iv...)
	h.add(12)
	h.n(size)
	h.add(0)
	h.add(8, 13)
	h.n(int64(len(files)))
	if len(files) > 1 {
		h.add(9)
		for _, f := range files[:len(files)-1] {
			h.n(f.Size)
		}
	}
	h.add(10, 1)
	for _, f := range files {
		h.crc(f.CRC)
	}
	h.add(0, 0)
	return h
}
func (idx index) layout(b, salt, iv []byte, block cipher.Block) ([]byte, []byte) {
	files := append([]member{{Name: "GhostIndex.json", Size: indexSize, CRC: crc32.ChecksumIEEE(b)}}, idx.Files...)
	var names header
	names.add(0)
	var size int64
	for _, f := range files {
		names.add(wide(f.Name + "\x00")...)
		size += f.Size
	}
	// Domain-separated IV for the data stream.
	dataIV := sha256.Sum256(iv)
	h := header{1, 4}
	h.add(streams(0, size, salt, dataIV[:16], files)...)
	h.add(5)
	h.n(int64(len(files)))
	h.add(17)
	h.n(int64(len(names)))
	h.add(names...)
	h.add(0, 0)
	enc := make([]byte, padded(int64(len(h))))
	copy(enc, h)
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(enc, enc)
	end := header{23}
	end.add(streams(padded(size), int64(len(h)), salt, iv, []member{{CRC: crc32.ChecksumIEEE(h)}})...)
	start := make([]byte, 32)
	copy(start, []byte{'7', 'z', 188, 175, 39, 28, 0, 4})
	binary.LittleEndian.PutUint64(start[12:], uint64(padded(size))+uint64(len(enc)))
	binary.LittleEndian.PutUint64(start[20:], uint64(len(end)))
	binary.LittleEndian.PutUint32(start[28:], crc32.ChecksumIEEE(end))
	binary.LittleEndian.PutUint32(start[8:], crc32.ChecksumIEEE(start[12:]))
	return start, append(enc, end...)
}

type blocks struct {
	dst  io.Writer
	mode cipher.BlockMode
	buf  []byte
}

func (w *blocks) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		take := min(len(p), 65536-len(w.buf))
		w.buf = append(w.buf, p[:take]...)
		p = p[take:]
		if count := len(w.buf) &^ 15; count > 0 {
			w.mode.CryptBlocks(w.buf[:count], w.buf[:count])
			if _, err := w.dst.Write(w.buf[:count]); err != nil {
				return 0, err
			}
			w.buf = append(w.buf[:0], w.buf[count:]...)
		}
	}
	return n, nil
}

type opener func(string) (io.ReadCloser, error)

func digest(r io.Reader, size int64) (member, error) {
	h, c := sha256.New(), crc32.NewIEEE()
	n, e := io.Copy(io.MultiWriter(h, c), io.LimitReader(r, size+1))
	if e != nil || n != size {
		return member{}, invalidArchive
	}
	return member{Size: n, CRC: c.Sum32(), SHA256: hex.EncodeToString(h.Sum(nil))}, nil
}
func (idx *index) add(name string, size int64, open opener) error {
	r, e := open(name)
	if e != nil {
		return e
	}
	m, e := digest(r, size)
	if e = errors.Join(e, r.Close()); e != nil {
		return e
	}
	m.Name = name
	idx.Files = append(idx.Files, m)
	return nil
}
func (idx index) write(out io.Writer, password string, open opener) error {
	b, e := json.Marshal(idx)
	if e != nil || len(b) > indexSize || password == "" {
		return invalidArchive
	}
	b = append(b, bytes.Repeat([]byte{' '}, indexSize-len(b))...)
	seed := make([]byte, 32)
	if _, e = rand.Read(seed); e != nil {
		return e
	}
	salt, iv := seed[:16], seed[16:]
	block := archiveKey(password, salt)
	start, tail := idx.layout(b, salt, iv, block)
	if _, e = out.Write(start); e != nil {
		return e
	}
	dataIV := sha256.Sum256(iv)
	w := &blocks{dst: out, mode: cipher.NewCBCEncrypter(block, dataIV[:16])}
	if _, e = w.Write(b); e != nil {
		return e
	}
	for _, m := range idx.Files {
		r, e := open(m.Name)
		if e != nil {
			return e
		}
		got, e := digest(io.TeeReader(r, w), m.Size)
		got.Name = m.Name
		if errors.Join(e, r.Close()) != nil || got != m {
			return invalidArchive
		}
	}
	if len(w.buf) > 0 {
		if _, e = w.Write(make([]byte, 16-len(w.buf))); e != nil {
			return e
		}
	}
	_, e = out.Write(tail)
	return e
}
func safeName(s string) bool {
	if !utf8.ValidString(s) || len(s) > 4096 || s == "." || path.Clean(s) != s || strings.HasPrefix(s, "/") || strings.ContainsAny(s, "\\:\x00<>\"|?*") {
		return false
	}
	for _, p := range strings.Split(s, "/") {
		if strings.TrimRight(p, " .") != p || p == "" || strings.ContainsAny(p, "\r\n\t") {
			return false
		}
	}
	return true
}

type archiveSink func(member, io.Reader) error

func readArchive(filename, password string, sink archiveSink) (index, error) {
	var idx index
	st, e := os.Lstat(filename)
	if e != nil || !st.Mode().IsRegular() || !secure(filename) || st.Size() < indexSize+100 || st.Size() > householdLimit+2<<20 || password == "" {
		return idx, invalidArchive
	}
	f, e := os.Open(filename)
	if e != nil {
		return idx, e
	}
	defer f.Close()
	start := make([]byte, 32)
	if _, e = io.ReadFull(f, start); e != nil {
		return idx, e
	}
	n := binary.LittleEndian.Uint64(start[20:])
	if n < 56 || n > 128 {
		return idx, invalidArchive
	}
	end := make([]byte, n)
	if _, e = f.ReadAt(end, st.Size()-int64(n)); e != nil {
		return idx, e
	}
	pos := bytes.Index(end, []byte{0x24, 6, 0xf1, 7, 1, 34, 0xc0 | rounds, 0xff})
	if pos < 0 || pos+40 > len(end) {
		return idx, invalidArchive
	}
	salt, iv := end[pos+8:pos+24], end[pos+24:pos+40]
	block := archiveKey(password, salt)
	dataIV := sha256.Sum256(iv)
	mode := cipher.NewCBCDecrypter(block, dataIV[:16])
	b := make([]byte, indexSize)
	if _, e = io.ReadFull(f, b); e != nil {
		return idx, e
	}
	mode.CryptBlocks(b, b)
	if json.Unmarshal(b, &idx) != nil || idx.Version != 1 || len(idx.Files) < 1 || len(idx.Files) > 24 || !valid(idx.ID, 32) || !valid(idx.Repo, 32) {
		return index{}, invalidArchive
	}
	size := int64(indexSize)
	seen := map[string]bool{}
	for _, m := range idx.Files {
		key := strings.ToLower(m.Name)
		if !validEntry(idx.Kind, m.Name) || seen[key] || m.Size <= 0 || m.Size > householdLimit || len(m.SHA256) != 64 {
			return index{}, invalidArchive
		}
		seen[key] = true
		size += m.Size
	}
	want, tail := idx.layout(b, salt, iv, block)
	buf := make([]byte, len(tail))
	if st.Size() != 32+padded(size)+int64(len(tail)) || !bytes.Equal(start, want) {
		return index{}, invalidArchive
	}
	if _, e = f.ReadAt(buf, 32+padded(size)); e != nil || !bytes.Equal(buf, tail) {
		return index{}, invalidArchive
	}
	if sink == nil {
		return idx, nil
	}
	r := &decryptReader{r: f, mode: mode, left: padded(size) - indexSize}
	for _, m := range idx.Files {
		h := sha256.New()
		crc := crc32.NewIEEE()
		limited := &io.LimitedReader{R: io.TeeReader(r, io.MultiWriter(h, crc)), N: m.Size}
		if e = sink(m, limited); e != nil {
			return idx, e
		}
		if limited.N != 0 || hex.EncodeToString(h.Sum(nil)) != m.SHA256 || crc.Sum32() != m.CRC {
			return idx, invalidArchive
		}
	}
	if len(r.buf) > 15 || !bytes.Equal(r.buf, make([]byte, len(r.buf))) {
		return idx, invalidArchive
	}
	return idx, nil
}

type decryptReader struct {
	r     io.Reader
	mode  cipher.BlockMode
	left  int64
	buf   []byte
	chunk [65536]byte
}

func (r *decryptReader) Read(p []byte) (int, error) {
	if len(r.buf) == 0 {
		if r.left == 0 {
			return 0, io.EOF
		}
		r.buf = r.chunk[:min(r.left, int64(len(r.chunk)))]
		if _, err := io.ReadFull(r.r, r.buf); err != nil {
			return 0, err
		}
		r.mode.CryptBlocks(r.buf, r.buf)
		r.left -= int64(len(r.buf))
	}
	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	return n, nil
}
