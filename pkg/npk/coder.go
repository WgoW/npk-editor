package npk

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const NPK_FLAG = "NeoplePack_Bill"

var KEY_HEADER = "puchikon@neople dungeon and fighter "
var NpkKey []byte

func init() {
	NpkKey = make([]byte, 256)
	copy(NpkKey, []byte(KEY_HEADER))
	dnf := []byte("DNF")
	for i := len(KEY_HEADER); i < 255; i++ {
		NpkKey[i] = dnf[i%3]
	}
	NpkKey[255] = 0
}

func GbkToUtf8(gbkData []byte) (string, error) {
	d, err := simplifiedchinese.GBK.NewDecoder().Bytes(gbkData)
	if err != nil {
		return "", err
	}
	return string(d), nil
}

func Utf8ToGbk(utf8Str string) ([]byte, error) {
	d, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(utf8Str))
	if err != nil {
		return nil, err
	}
	return d, nil
}

// DecryptPath decrypts the XOR-encrypted 256-byte path from DNF NPK index
func DecryptPath(encrypted []byte) string {
	var decrypted []byte
	for i := 0; i < 256 && i < len(encrypted); i++ {
		b := encrypted[i] ^ NpkKey[i]
		if b == 0 {
			break
		}
		decrypted = append(decrypted, b)
	}
	if utf8Str, err := GbkToUtf8(decrypted); err == nil {
		return utf8Str
	}
	return string(decrypted)
}

// EncryptPath encrypts a path string into a 256-byte XOR-encrypted slice
func EncryptPath(path string) []byte {
	encrypted := make([]byte, 256)
	pathBytes := []byte(path)
	if gbkBytes, err := Utf8ToGbk(path); err == nil {
		pathBytes = gbkBytes
	}
	copy(encrypted, pathBytes)
	for i := 0; i < 256; i++ {
		encrypted[i] ^= NpkKey[i]
	}
	return encrypted
}

// CompileHash calculates the DNF NPK SHA256 checksum
func CompileHash(data []byte) []byte {
	if len(data) == 0 {
		return []byte{}
	}
	length := (len(data) / 17) * 17
	hash := sha256.Sum256(data[:length])
	return hash[:]
}

// NpkEntry represents an album (IMG or OGG) info in the NPK file index
type NpkEntry struct {
	Offset uint32
	Length uint32
	Path   string
}

// ReadNpkHeader reads the NPK file header and returns the entries
func ReadNpkHeader(r io.ReadSeeker) ([]*NpkEntry, error) {
	// Read flag
	var flagBuf []byte
	var b [1]byte
	for {
		if _, err := r.Read(b[:]); err != nil {
			return nil, err
		}
		if b[0] == 0 {
			break
		}
		flagBuf = append(flagBuf, b[0])
	}
	flag := string(flagBuf)
	if flag != NPK_FLAG {
		return nil, errors.New("invalid NPK header flag: " + flag)
	}

	// Read count
	var count uint32
	if err := binary.Read(r, binary.LittleEndian, &count); err != nil {
		return nil, err
	}

	entries := make([]*NpkEntry, count)
	for i := uint32(0); i < count; i++ {
		var entry NpkEntry
		if err := binary.Read(r, binary.LittleEndian, &entry.Offset); err != nil {
			return nil, err
		}
		if err := binary.Read(r, binary.LittleEndian, &entry.Length); err != nil {
			return nil, err
		}
		var pathBuf [256]byte
		if _, err := io.ReadFull(r, pathBuf[:]); err != nil {
			return nil, err
		}
		entry.Path = DecryptPath(pathBuf[:])
		entries[i] = &entry
	}

	return entries, nil
}

// NpkFile holds NPK information and its loaded albums
type NpkFile struct {
	FilePath string
	Entries  []*NpkEntry
	Albums   []*Album
}

// OpenNpk opens and parses an NPK file
func OpenNpk(path string) (*NpkFile, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	entries, err := ReadNpkHeader(file)
	if err != nil {
		return nil, err
	}

	npk := &NpkFile{
		FilePath: path,
		Entries:  entries,
		Albums:   make([]*Album, len(entries)),
	}

	for i, entry := range entries {
		album := &Album{
			Path:   entry.Path,
			Offset: entry.Offset,
			Length: entry.Length,
		}
		if err := album.ReadFrom(file); err != nil {
			return nil, err
		}
		npk.Albums[i] = album
	}

	// Resolve redirect targets among albums (same offset means target redirection)
	offsetMap := make(map[uint32]*Album)
	for _, album := range npk.Albums {
		if target, exists := offsetMap[album.Offset]; exists {
			album.Target = target
		} else {
			offsetMap[album.Offset] = album
		}
	}

	return npk, nil
}

// Save compiles and writes the NpkFile back to a destination path
func (n *NpkFile) Save(destPath string) error {
	// First, compile all albums to binary data (only if not redirected)
	albumBytes := make([][]byte, len(n.Albums))
	for i, album := range n.Albums {
		if album.Target == nil {
			data, err := album.CompileImgData()
			if err != nil {
				return fmt.Errorf("failed to compile album %s: %w", album.Path, err)
			}
			albumBytes[i] = data
		}
	}

	// Calculate offsets
	// Offset starts at: 52 + count * 264
	offset := uint32(52 + len(n.Albums)*264)
	for i, album := range n.Albums {
		if album.Target == nil {
			album.Offset = offset
			album.Length = uint32(len(albumBytes[i]))
			offset += album.Length
		}
	}

	// Resolve offsets for redirected albums
	for _, album := range n.Albums {
		if album.Target != nil {
			album.Offset = album.Target.Offset
			album.Length = album.Target.Length
		}
	}

	// Build directory index buffer
	var dirBuf bytes.Buffer
	dirBuf.Write(append([]byte(NPK_FLAG), 0)) // "NeoplePack_Bill\0" (16 bytes)
	binary.Write(&dirBuf, binary.LittleEndian, int32(len(n.Albums)))
	for _, album := range n.Albums {
		binary.Write(&dirBuf, binary.LittleEndian, album.Offset)
		binary.Write(&dirBuf, binary.LittleEndian, album.Length)
		dirBuf.Write(EncryptPath(album.Path))
	}

	// Write everything to the destination file
	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()

	// Write directory index
	indexData := dirBuf.Bytes()
	if _, err := f.Write(indexData); err != nil {
		return err
	}

	// Write hash
	hash := CompileHash(indexData)
	if _, err := f.Write(hash); err != nil {
		return err
	}

	// Write album payloads
	for i, album := range n.Albums {
		if album.Target == nil {
			if _, err := f.Write(albumBytes[i]); err != nil {
				return err
			}
		}
	}

	return nil
}
