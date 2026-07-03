package npk

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
)

type ColorBits int

const (
	ARGB_1555 ColorBits = 0x0e
	ARGB_4444 ColorBits = 0x0f
	ARGB_8888 ColorBits = 0x10
	LINK      ColorBits = 0x11
	DXT_1     ColorBits = 0x12
	DXT_3     ColorBits = 0x13
	DXT_5     ColorBits = 0x14
	UNKNOWN   ColorBits = 0x00
)

type CompressMode int

const (
	COMPRESS_NONE     CompressMode = 0x05
	COMPRESS_ZLIB     CompressMode = 0x06
	COMPRESS_DDS_ZLIB CompressMode = 0x07
	COMPRESS_UNKNOWN  CompressMode = 0x01
)

type ImgVersion uint32

const (
	VerOther ImgVersion = 0x00
	Ver1     ImgVersion = 0x01
	Ver2     ImgVersion = 0x02
	Ver4     ImgVersion = 0x04
	Ver5     ImgVersion = 0x05
	Ver6     ImgVersion = 0x06
)

// Texture represents a texture in Ver 5 IMG
type Texture struct {
	Version    uint32
	Type       ColorBits
	Index      int
	Length     uint32
	FullLength uint32
	Width      uint32
	Height     uint32
	Data       []byte
}

// TextureInfo represents Ver 5 Sprite texture mapping
type TextureInfo struct {
	Unknown    int32
	TextureId  int32
	LeftUpX    int32
	LeftUpY    int32
	RightDownX int32
	RightDownY int32
	Top        int32
}

// Sprite represents a frame inside an IMG file
type Sprite struct {
	Index        int
	Type         ColorBits
	TargetIndex  int32
	CompressMode CompressMode
	Width        int32
	Height       int32
	Length       int32 // Size of compressed data in stream
	X            int32
	Y            int32
	FrameWidth   int32
	FrameHeight  int32
	Data         []byte // Raw pixel or zlib compressed data

	// Resolved targets
	Target *Sprite

	// Ver 5 mapping
	TexInfo *TextureInfo
}

// Album represents a single IMG file
type Album struct {
	Path        string
	Offset      uint32
	Length      uint32
	Version     ImgVersion
	IndexLength int64
	Count       int32

	Sprites    []*Sprite
	Tables     [][]color.RGBA
	TableIndex int

	Textures []*Texture
	Target   *Album
}

// ReadFrom reads an Album (IMG file) from the stream
func (a *Album) ReadFrom(r io.ReadSeeker) error {
	if _, err := r.Seek(int64(a.Offset), io.SeekStart); err != nil {
		return err
	}

	// Read magic flag
	var flagBuf []byte
	var b [1]byte
	for {
		if _, err := r.Read(b[:]); err != nil {
			return err
		}
		if b[0] == 0 {
			break
		}
		flagBuf = append(flagBuf, b[0])
	}
	flag := string(flagBuf)

	if flag == "Neople Img File" {
		if err := binary.Read(r, binary.LittleEndian, &a.IndexLength); err != nil {
			return err
		}
		var version uint32
		if err := binary.Read(r, binary.LittleEndian, &version); err != nil {
			return err
		}
		a.Version = ImgVersion(version)
		if err := binary.Read(r, binary.LittleEndian, &a.Count); err != nil {
			return err
		}

		if a.Count < 0 || a.Count > 100000 {
			return fmt.Errorf("invalid sprite count in IMG header: %d", a.Count)
		}

		if a.Version == Ver4 {
			// Read palette
			var paletteSize int32
			if err := binary.Read(r, binary.LittleEndian, &paletteSize); err != nil {
				return err
			}
			table, err := readPalette(r, int(paletteSize))
			if err != nil {
				return err
			}
			a.Tables = [][]color.RGBA{table}
		} else if a.Version == Ver6 {
			// Read multiple palettes
			var numTables int32
			if err := binary.Read(r, binary.LittleEndian, &numTables); err != nil {
				return err
			}
			if numTables < 0 || numTables > 100 {
				return fmt.Errorf("invalid palette table count in IMG: %d", numTables)
			}
			a.Tables = make([][]color.RGBA, numTables)
			for i := int32(0); i < numTables; i++ {
				var tableSize int32
				if err := binary.Read(r, binary.LittleEndian, &tableSize); err != nil {
					return err
				}
				table, err := readPalette(r, int(tableSize))
				if err != nil {
					return err
				}
				a.Tables[i] = table
			}
		} else if a.Version == Ver5 {
			var numTextures int32
			if err := binary.Read(r, binary.LittleEndian, &numTextures); err != nil {
				return err
			}
			if numTextures < 0 || numTextures > 10000 {
				return fmt.Errorf("invalid texture count in Ver5 IMG: %d", numTextures)
			}
			var albumLength uint32
			if err := binary.Read(r, binary.LittleEndian, &albumLength); err != nil {
				return err
			}
			// Wait, Ver5 count table
			var countPalette int32
			if err := binary.Read(r, binary.LittleEndian, &countPalette); err != nil {
				return err
			}
			table, err := readPalette(r, int(countPalette))
			if err != nil {
				return err
			}
			a.Tables = [][]color.RGBA{table}

			a.Textures = make([]*Texture, numTextures)
			for i := int32(0); i < numTextures; i++ {
				tex := &Texture{Index: int(i)}
				if err := binary.Read(r, binary.LittleEndian, &tex.Version); err != nil {
					return err
				}
				if err := binary.Read(r, binary.LittleEndian, &tex.Type); err != nil {
					return err
				}
				var idx int32
				if err := binary.Read(r, binary.LittleEndian, &idx); err != nil {
					return err
				}
				if err := binary.Read(r, binary.LittleEndian, &tex.Length); err != nil {
					return err
				}
				if err := binary.Read(r, binary.LittleEndian, &tex.FullLength); err != nil {
					return err
				}
				if err := binary.Read(r, binary.LittleEndian, &tex.Width); err != nil {
					return err
				}
				if err := binary.Read(r, binary.LittleEndian, &tex.Height); err != nil {
					return err
				}
				if tex.Length < 0 || tex.Length > 50*1024*1024 {
					return fmt.Errorf("invalid texture payload length: %d", tex.Length)
				}
				if tex.Width < 0 || tex.Width > 16384 || tex.Height < 0 || tex.Height > 16384 {
					return fmt.Errorf("invalid texture size: %dx%d", tex.Width, tex.Height)
				}
				a.Textures[i] = tex
			}
		}

		// Read sprite metadata
		a.Sprites = make([]*Sprite, a.Count)
		linkTargets := make(map[int]int32)
		var ver2List []int

		for i := int32(0); i < a.Count; i++ {
			s := &Sprite{Index: int(i)}
			var colorType int32
			if err := binary.Read(r, binary.LittleEndian, &colorType); err != nil {
				return err
			}
			s.Type = ColorBits(colorType)
			a.Sprites[i] = s

			if s.Type == LINK {
				var target int32
				if err := binary.Read(r, binary.LittleEndian, &target); err != nil {
					return err
				}
				linkTargets[int(i)] = target
				continue
			}

			var compressMode int32
			if err := binary.Read(r, binary.LittleEndian, &compressMode); err != nil {
				return err
			}
			s.CompressMode = CompressMode(compressMode)
			if err := binary.Read(r, binary.LittleEndian, &s.Width); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.Height); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.Length); err != nil {
				return err
			}
			// If dimensions are out of valid range, this sprite uses an unknown/unsupported layout.
			// Treat it as an empty placeholder rather than crashing the whole NPK load.
			if s.Width < 0 || s.Width > 16384 || s.Height < 0 || s.Height > 16384 {
				// Best-effort: read X/Y/FrameWidth/FrameHeight to keep stream aligned,
				// then mark sprite as empty and continue.
				var dummy int32
				for k := 0; k < 4; k++ {
					_ = binary.Read(r, binary.LittleEndian, &dummy)
				}
				s.Width = 0
				s.Height = 0
				s.Length = 0
				s.CompressMode = COMPRESS_NONE
				continue
			}
			if s.CompressMode != COMPRESS_NONE && (s.Length < 0 || s.Length > 50*1024*1024) {
				// Payload length out of range — skip gracefully
				var dummy int32
				for k := 0; k < 4; k++ {
					_ = binary.Read(r, binary.LittleEndian, &dummy)
				}
				s.Width = 0
				s.Height = 0
				s.Length = 0
				s.CompressMode = COMPRESS_NONE
				continue
			}
			if err := binary.Read(r, binary.LittleEndian, &s.X); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.Y); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.FrameWidth); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.FrameHeight); err != nil {
				return err
			}

			if a.Version == Ver5 {
				if s.Type < LINK && s.Length != 0 {
					ver2List = append(ver2List, int(i))
				} else {
					var info TextureInfo
					if err := binary.Read(r, binary.LittleEndian, &info.Unknown); err != nil {
						return err
					}
					if err := binary.Read(r, binary.LittleEndian, &info.TextureId); err != nil {
						return err
					}
					if err := binary.Read(r, binary.LittleEndian, &info.LeftUpX); err != nil {
						return err
					}
					if err := binary.Read(r, binary.LittleEndian, &info.LeftUpY); err != nil {
						return err
					}
					if err := binary.Read(r, binary.LittleEndian, &info.RightDownX); err != nil {
						return err
					}
					if err := binary.Read(r, binary.LittleEndian, &info.RightDownY); err != nil {
						return err
					}
					if err := binary.Read(r, binary.LittleEndian, &info.Top); err != nil {
						return err
					}
					s.TexInfo = &info
				}
			} else {
				ver2List = append(ver2List, int(i))
			}
		}

		// Resolve links
		for idx, targetIdx := range linkTargets {
			if targetIdx >= 0 && targetIdx < a.Count && int(targetIdx) != idx {
				target := a.Sprites[targetIdx]
				a.Sprites[idx].Target = target
				a.Sprites[idx].Width = target.Width
				a.Sprites[idx].Height = target.Height
				a.Sprites[idx].X = target.X
				a.Sprites[idx].Y = target.Y
				a.Sprites[idx].FrameWidth = target.FrameWidth
				a.Sprites[idx].FrameHeight = target.FrameHeight
			}
		}

		// Read texture payloads for Ver 5
		if a.Version == Ver5 {
			for _, tex := range a.Textures {
				tex.Data = make([]byte, tex.Length)
				if _, err := io.ReadFull(r, tex.Data); err != nil {
					return err
				}
			}
		}

		// Read pixel payloads
		for _, idx := range ver2List {
			s := a.Sprites[idx]
			if s.CompressMode == COMPRESS_NONE {
				bits := s.Type
				if a.Version == Ver4 && bits == ARGB_1555 {
					bits = ARGB_8888
				}
				bytesPerPixel := 2
				if bits == ARGB_8888 {
					bytesPerPixel = 4
				}
				s.Length = s.Width * s.Height * int32(bytesPerPixel)
			}
			if s.Length < 0 || s.Length > 50*1024*1024 {
				// Skip this sprite's payload instead of crashing the whole load
				s.Width = 0
				s.Height = 0
				s.Length = 0
				continue
			}
			s.Data = make([]byte, s.Length)
			if _, err := io.ReadFull(r, s.Data); err != nil {
				return err
			}
		}

	} else if flag == "Neople Image File" {
		a.Version = Ver1
		var indexLength int32
		if err := binary.Read(r, binary.LittleEndian, &indexLength); err != nil {
			return err
		}
		a.IndexLength = int64(indexLength)
		if _, err := r.Seek(2, io.SeekCurrent); err != nil {
			return err
		}
		var ver int32
		if err := binary.Read(r, binary.LittleEndian, &ver); err != nil {
			return err
		}
		if err := binary.Read(r, binary.LittleEndian, &a.Count); err != nil {
			return err
		}

		a.Sprites = make([]*Sprite, a.Count)
		linkTargets := make(map[int]int32)

		for i := int32(0); i < a.Count; i++ {
			s := &Sprite{Index: int(i)}
			var colorType int32
			if err := binary.Read(r, binary.LittleEndian, &colorType); err != nil {
				return err
			}
			s.Type = ColorBits(colorType)
			a.Sprites[i] = s

			if s.Type == LINK {
				var target int32
				if err := binary.Read(r, binary.LittleEndian, &target); err != nil {
					return err
				}
				linkTargets[int(i)] = target
				continue
			}

			var compressMode int32
			if err := binary.Read(r, binary.LittleEndian, &compressMode); err != nil {
				return err
			}
			s.CompressMode = CompressMode(compressMode)
			if err := binary.Read(r, binary.LittleEndian, &s.Width); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.Height); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.Length); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.X); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.Y); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.FrameWidth); err != nil {
				return err
			}
			if err := binary.Read(r, binary.LittleEndian, &s.FrameHeight); err != nil {
				return err
			}

			// Gracefully skip sprites with invalid dimensions or payload sizes
			if s.Width < 0 || s.Width > 16384 || s.Height < 0 || s.Height > 16384 {
				s.Width = 0
				s.Height = 0
				s.Length = 0
				s.CompressMode = COMPRESS_NONE
				continue
			}

			if s.CompressMode == COMPRESS_NONE {
				bytesPerPixel := 2
				if s.Type == ARGB_8888 {
					bytesPerPixel = 4
				}
				s.Length = s.Width * s.Height * int32(bytesPerPixel)
			}
			if s.Length < 0 || s.Length > 50*1024*1024 {
				s.Width = 0
				s.Height = 0
				s.Length = 0
				s.CompressMode = COMPRESS_NONE
				continue
			}
			s.Data = make([]byte, s.Length)
			if _, err := io.ReadFull(r, s.Data); err != nil {
				return err
			}
		}

		// Resolve links
		for idx, targetIdx := range linkTargets {
			if targetIdx >= 0 && targetIdx < a.Count && int(targetIdx) != idx {
				target := a.Sprites[targetIdx]
				a.Sprites[idx].Target = target
				a.Sprites[idx].Width = target.Width
				a.Sprites[idx].Height = target.Height
				a.Sprites[idx].X = target.X
				a.Sprites[idx].Y = target.Y
				a.Sprites[idx].FrameWidth = target.FrameWidth
				a.Sprites[idx].FrameHeight = target.FrameHeight
			}
		}

	} else {
		// Non-image format (e.g. OGG)
		a.Version = VerOther
		if _, err := r.Seek(int64(a.Offset), io.SeekStart); err != nil {
			return err
		}
		data := make([]byte, a.Length)
		if _, err := io.ReadFull(r, data); err != nil {
			return err
		}
		a.Sprites = []*Sprite{
			{
				Index: 0,
				Type:  UNKNOWN,
				Data:  data,
			},
		}
	}

	return nil
}

func readPalette(r io.Reader, count int) ([]color.RGBA, error) {
	table := make([]color.RGBA, count)
	for i := 0; i < count; i++ {
		var c color.RGBA
		// DNF palette is R, G, B, A order in bytes
		if err := binary.Read(r, binary.LittleEndian, &c.R); err != nil {
			return nil, err
		}
		if err := binary.Read(r, binary.LittleEndian, &c.G); err != nil {
			return nil, err
		}
		if err := binary.Read(r, binary.LittleEndian, &c.B); err != nil {
			return nil, err
		}
		if err := binary.Read(r, binary.LittleEndian, &c.A); err != nil {
			return nil, err
		}
		table[i] = c
	}
	return table, nil
}

func writePalette(w io.Writer, table []color.RGBA) error {
	for _, c := range table {
		if err := binary.Write(w, binary.LittleEndian, c.R); err != nil {
			return err
		}
		if err := binary.Write(w, binary.LittleEndian, c.G); err != nil {
			return err
		}
		if err := binary.Write(w, binary.LittleEndian, c.B); err != nil {
			return err
		}
		if err := binary.Write(w, binary.LittleEndian, c.A); err != nil {
			return err
		}
	}
	return nil
}

// DecodeToRGBA decodes the Sprite pixels into standard RGBA bytes (R, G, B, A in sequence)
func (s *Sprite) DecodeToRGBA(album *Album) ([]byte, error) {
	if s.Type == LINK {
		if s.Target == nil {
			return nil, errors.New("link target not resolved")
		}
		return s.Target.DecodeToRGBA(album)
	}

	if len(s.Data) == 0 {
		return make([]byte, s.Width*s.Height*4), nil
	}

	pixelData := s.Data
	if s.CompressMode == COMPRESS_ZLIB {
		size := int(s.Width * s.Height)
		if s.Type == ARGB_8888 {
			size *= 4
		} else {
			size *= 2
		}
		var err error
		pixelData, err = zlibDecompress(pixelData, size)
		if err != nil {
			return nil, fmt.Errorf("zlib decompress failed: %w", err)
		}
	}

	rgba := make([]byte, s.Width*s.Height*4)
	outOffset := 0

	// Handle different color formats
	switch s.Type {
	case ARGB_8888:
		// Stored as BGRA
		for i := 0; i < len(pixelData) && outOffset < len(rgba); i += 4 {
			if i+3 >= len(pixelData) {
				break
			}
			rgba[outOffset+0] = pixelData[i+2] // R
			rgba[outOffset+1] = pixelData[i+1] // G
			rgba[outOffset+2] = pixelData[i+0] // B
			rgba[outOffset+3] = pixelData[i+3] // A
			outOffset += 4
		}
	case ARGB_1555:
		if album.Version == Ver4 || album.Version == Ver6 {
			// Indexed color using palette table
			if len(album.Tables) <= album.TableIndex {
				return nil, errors.New("palette index out of bounds")
			}
			table := album.Tables[album.TableIndex]
			if len(table) == 0 {
				return nil, errors.New("empty palette table for indexed color")
			}
			for i := 0; i < len(pixelData) && outOffset < len(rgba); i++ {
				idx := int(pixelData[i]) % len(table)
				c := table[idx]
				rgba[outOffset+0] = c.R
				rgba[outOffset+1] = c.G
				rgba[outOffset+2] = c.B
				rgba[outOffset+3] = c.A
				outOffset += 4
			}
		} else {
			// Standard ARGB 1555 (2 bytes per pixel)
			for i := 0; i < len(pixelData)-1 && outOffset < len(rgba); i += 2 {
				bs0 := pixelData[i]
				bs1 := pixelData[i+1]

				a := bs1 >> 7
				r := (bs1 >> 2) & 0x1f
				g := (bs0 >> 5) | ((bs1 & 3) << 3)
				b := bs0 & 0x1f

				if a > 0 {
					a = 0xff
				}
				r = (r << 3) | (r >> 2)
				g = (g << 3) | (g >> 2)
				b = (b << 3) | (b >> 2)

				rgba[outOffset+0] = r
				rgba[outOffset+1] = g
				rgba[outOffset+2] = b
				rgba[outOffset+3] = a
				outOffset += 4
			}
		}
	case ARGB_4444:
		for i := 0; i < len(pixelData)-1 && outOffset < len(rgba); i += 2 {
			bs0 := pixelData[i]
			bs1 := pixelData[i+1]

			a := bs1 & 0xf0
			r := (bs1 & 0x0f) << 4
			g := bs0 & 0xf0
			b := (bs0 & 0x0f) << 4

			rgba[outOffset+0] = r
			rgba[outOffset+1] = g
			rgba[outOffset+2] = b
			rgba[outOffset+3] = a
			outOffset += 4
		}
	default:
		return nil, fmt.Errorf("unsupported color type: 0x%x", s.Type)
	}

	return rgba, nil
}

// ConvertToPNG encodes the sprite to a PNG image bytes
func (s *Sprite) ConvertToPNG(album *Album) ([]byte, error) {
	rgbaBytes, err := s.DecodeToRGBA(album)
	if err != nil {
		return nil, err
	}

	img := image.NewRGBA(image.Rect(0, 0, int(s.Width), int(s.Height)))
	copy(img.Pix, rgbaBytes)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// EncodePixelRGBA converts R, G, B, A values into the corresponding ColorBits format
func EncodePixelRGBA(r, g, b, a byte, bits ColorBits) []byte {
	switch bits {
	case ARGB_8888:
		return []byte{b, g, r, a} // BGRA
	case ARGB_1555:
		aBit := a >> 7 // 1 bit
		rVal := r >> 3 // 5 bits
		gVal := g >> 3 // 5 bits
		bVal := b >> 3 // 5 bits
		left := ((gVal & 7) << 5) | bVal
		right := (aBit << 7) | (rVal << 2) | (gVal >> 3)
		return []byte{left, right}
	case ARGB_4444:
		left := (g & 0xf0) | (b >> 4)
		right := (a & 0xf0) | (r >> 4)
		return []byte{left, right}
	}
	return nil
}

// CompileImgData packages the Album structures into compiled IMG binary bytes
func (a *Album) CompileImgData() ([]byte, error) {
	if a.Version == VerOther {
		// Non-image files like sound .ogg
		if len(a.Sprites) > 0 {
			return a.Sprites[0].Data, nil
		}
		return []byte{}, nil
	}

	var metadataBuf bytes.Buffer
	var payloadBuf bytes.Buffer

	// Build metadata and payload
	for _, s := range a.Sprites {
		binary.Write(&metadataBuf, binary.LittleEndian, int32(s.Type))
		if s.Type == LINK {
			binary.Write(&metadataBuf, binary.LittleEndian, s.TargetIndex)
			continue
		}

		// Re-compress the raw pixel data if ZLIB is used
		var spriteData []byte
		if s.CompressMode == COMPRESS_ZLIB {
			var err error
			spriteData, err = zlibCompress(s.Data)
			if err != nil {
				return nil, err
			}
		} else {
			spriteData = s.Data
		}
		s.Length = int32(len(spriteData))

		binary.Write(&metadataBuf, binary.LittleEndian, int32(s.CompressMode))
		binary.Write(&metadataBuf, binary.LittleEndian, s.Width)
		binary.Write(&metadataBuf, binary.LittleEndian, s.Height)
		binary.Write(&metadataBuf, binary.LittleEndian, s.Length)
		binary.Write(&metadataBuf, binary.LittleEndian, s.X)
		binary.Write(&metadataBuf, binary.LittleEndian, s.Y)
		binary.Write(&metadataBuf, binary.LittleEndian, s.FrameWidth)
		binary.Write(&metadataBuf, binary.LittleEndian, s.FrameHeight)

		payloadBuf.Write(spriteData)
	}

	a.IndexLength = int64(metadataBuf.Len())

	var out bytes.Buffer
	if a.Version > Ver1 {
		// Write "Neople Img File\0"
		out.Write(append([]byte("Neople Img File"), 0))
		binary.Write(&out, binary.LittleEndian, a.IndexLength)
		binary.Write(&out, binary.LittleEndian, uint32(a.Version))
		binary.Write(&out, binary.LittleEndian, int32(len(a.Sprites)))
	} else {
		// Ver 1
		out.Write(append([]byte("Neople Image File"), 0))
		binary.Write(&out, binary.LittleEndian, int32(metadataBuf.Len()))
		// Seek(2) in Ver 1 reader: we write 2 dummy bytes
		out.Write([]byte{0, 0})
		binary.Write(&out, binary.LittleEndian, uint32(a.Version))
		binary.Write(&out, binary.LittleEndian, int32(len(a.Sprites)))
	}

	// Write Palettes (only for Ver 4 and 6, Ver 5 not fully editable but we preserve structure)
	if a.Version == Ver4 {
		if len(a.Tables) > 0 {
			binary.Write(&out, binary.LittleEndian, int32(len(a.Tables[0])))
			writePalette(&out, a.Tables[0])
		} else {
			binary.Write(&out, binary.LittleEndian, int32(0))
		}
	} else if a.Version == Ver6 {
		binary.Write(&out, binary.LittleEndian, int32(len(a.Tables)))
		for _, table := range a.Tables {
			binary.Write(&out, binary.LittleEndian, int32(len(table)))
			writePalette(&out, table)
		}
	}

	// In Ver 1, metadata and payloads are interleaved in a different way or in order?
	// Wait, in FirstHandler:
	// ms.Write(entity.Data) is written immediately after each sprite metadata!
	// Yes! In Ver 1, metadataBuf is actually the interleaved metadata + payload.
	// But in our CompileImgData, if a.Version == Ver1, we need to interleave them.
	if a.Version == Ver1 {
		var ver1Buf bytes.Buffer
		for _, s := range a.Sprites {
			binary.Write(&ver1Buf, binary.LittleEndian, int32(s.Type))
			if s.Type == LINK {
				binary.Write(&ver1Buf, binary.LittleEndian, s.TargetIndex)
				continue
			}
			binary.Write(&ver1Buf, binary.LittleEndian, int32(s.CompressMode))
			binary.Write(&ver1Buf, binary.LittleEndian, s.Width)
			binary.Write(&ver1Buf, binary.LittleEndian, s.Height)
			binary.Write(&ver1Buf, binary.LittleEndian, s.Length)
			binary.Write(&ver1Buf, binary.LittleEndian, s.X)
			binary.Write(&ver1Buf, binary.LittleEndian, s.Y)
			binary.Write(&ver1Buf, binary.LittleEndian, s.FrameWidth)
			binary.Write(&ver1Buf, binary.LittleEndian, s.FrameHeight)
			ver1Buf.Write(s.Data)
		}
		// Write the size of index section (which is ver1Buf.Len())
		// Wait, let's write correct index length
		out.Reset()
		out.Write(append([]byte("Neople Image File"), 0))
		binary.Write(&out, binary.LittleEndian, int32(ver1Buf.Len()))
		out.Write([]byte{0, 0})
		binary.Write(&out, binary.LittleEndian, uint32(a.Version))
		binary.Write(&out, binary.LittleEndian, int32(len(a.Sprites)))
		out.Write(ver1Buf.Bytes())
	} else {
		out.Write(metadataBuf.Bytes())
		out.Write(payloadBuf.Bytes())
	}

	return out.Bytes(), nil
}

func zlibDecompress(data []byte, size int) ([]byte, error) {
	b := bytes.NewReader(data)
	r, err := zlib.NewReader(b)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	out := make([]byte, size)
	n, err := io.ReadFull(r, out)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return nil, err
	}
	return out[:n], nil
}

func zlibCompress(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
