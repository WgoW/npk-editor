package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"npk-editor/pkg/npk"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type NpkService struct {
	activeNpk *npk.NpkFile
}

type AlbumInfo struct {
	Index   int    `json:"index"`
	Path    string `json:"path"`
	Size    uint32 `json:"size"`
	Version string `json:"version"`
}

type SpriteInfo struct {
	Index        int    `json:"index"`
	Type         string `json:"type"`
	TargetIndex  int32  `json:"targetIndex"`
	CompressMode string `json:"compressMode"`
	Width        int32  `json:"width"`
	Height       int32  `json:"height"`
	X            int32  `json:"x"`
	Y            int32  `json:"y"`
	FrameWidth   int32  `json:"frameWidth"`
	FrameHeight  int32  `json:"frameHeight"`
	Preview      string `json:"preview,omitempty"` // base64 PNG
}

func (s *NpkService) SelectAndOpenNpk() ([]AlbumInfo, error) {
	app := application.Get()
	if app == nil {
		return nil, errors.New("failed to get Wails application instance")
	}

	path, err := app.Dialog.OpenFile().
		SetTitle("Select DNF NPK File").
		AddFilter("DNF NPK Files (*.NPK, *.npk)", "*.NPK;*.npk").
		PromptForSingleSelection()

	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, errors.New("no file selected")
	}

	return s.OpenNpk(path)
}

func (s *NpkService) OpenNpk(path string) ([]AlbumInfo, error) {
	npkFile, err := npk.OpenNpk(path)
	if err != nil {
		return nil, err
	}

	s.activeNpk = npkFile

	infos := make([]AlbumInfo, len(npkFile.Albums))
	for i, album := range npkFile.Albums {
		versionStr := "Ver2"
		switch album.Version {
		case npk.Ver1:
			versionStr = "Ver1"
		case npk.Ver4:
			versionStr = "Ver4"
		case npk.Ver5:
			versionStr = "Ver5"
		case npk.Ver6:
			versionStr = "Ver6"
		case npk.VerOther:
			versionStr = "Other"
		}

		infos[i] = AlbumInfo{
			Index:   i,
			Path:    album.Path,
			Size:    album.Length,
			Version: versionStr,
		}
	}

	return infos, nil
}

func (s *NpkService) GetSprites(albumIndex int) ([]SpriteInfo, error) {
	if s.activeNpk == nil {
		return nil, errors.New("no active NPK file loaded")
	}
	if albumIndex < 0 || albumIndex >= len(s.activeNpk.Albums) {
		return nil, fmt.Errorf("album index %d out of bounds", albumIndex)
	}

	album := s.activeNpk.Albums[albumIndex]
	infos := make([]SpriteInfo, len(album.Sprites))

	for i, sprite := range album.Sprites {
		var previewBase64 string
		if sprite.Type != npk.LINK && sprite.Width > 0 && sprite.Height > 0 {
			pngBytes, err := sprite.ConvertToPNG(album)
			if err == nil {
				previewBase64 = "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
			}
		}

		typeStr := "ARGB_8888"
		switch sprite.Type {
		case npk.ARGB_1555:
			typeStr = "ARGB_1555"
		case npk.ARGB_4444:
			typeStr = "ARGB_4444"
		case npk.LINK:
			typeStr = "LINK"
		case npk.DXT_1:
			typeStr = "DXT_1"
		case npk.DXT_3:
			typeStr = "DXT_3"
		case npk.DXT_5:
			typeStr = "DXT_5"
		case npk.UNKNOWN:
			typeStr = "UNKNOWN"
		}

		compressStr := "ZLIB"
		switch sprite.CompressMode {
		case npk.COMPRESS_NONE:
			compressStr = "NONE"
		case npk.COMPRESS_DDS_ZLIB:
			compressStr = "DDS_ZLIB"
		case npk.COMPRESS_UNKNOWN:
			compressStr = "UNKNOWN"
		}

		infos[i] = SpriteInfo{
			Index:        i,
			Type:         typeStr,
			TargetIndex:  sprite.TargetIndex,
			CompressMode: compressStr,
			Width:        sprite.Width,
			Height:       sprite.Height,
			X:            sprite.X,
			Y:            sprite.Y,
			FrameWidth:   sprite.FrameWidth,
			FrameHeight:  sprite.FrameHeight,
			Preview:      previewBase64,
		}
	}

	return infos, nil
}

func (s *NpkService) UpdateSpriteCoords(albumIndex, spriteIndex int, x, y int32) error {
	if s.activeNpk == nil {
		return errors.New("no active NPK file loaded")
	}
	if albumIndex < 0 || albumIndex >= len(s.activeNpk.Albums) {
		return fmt.Errorf("album index %d out of bounds", albumIndex)
	}
	album := s.activeNpk.Albums[albumIndex]
	if spriteIndex < 0 || spriteIndex >= len(album.Sprites) {
		return fmt.Errorf("sprite index %d out of bounds", spriteIndex)
	}

	sprite := album.Sprites[spriteIndex]
	sprite.X = x
	sprite.Y = y
	return nil
}

func (s *NpkService) UpdateSpriteFrameSize(albumIndex, spriteIndex int, frameWidth, frameHeight int32) error {
	if s.activeNpk == nil {
		return errors.New("no active NPK file loaded")
	}
	if albumIndex < 0 || albumIndex >= len(s.activeNpk.Albums) {
		return fmt.Errorf("album index %d out of bounds", albumIndex)
	}
	album := s.activeNpk.Albums[albumIndex]
	if spriteIndex < 0 || spriteIndex >= len(album.Sprites) {
		return fmt.Errorf("sprite index %d out of bounds", spriteIndex)
	}

	sprite := album.Sprites[spriteIndex]
	sprite.FrameWidth = frameWidth
	sprite.FrameHeight = frameHeight
	return nil
}

func (s *NpkService) ReplaceSprite(albumIndex, spriteIndex int, pngBase64 string, colorBitsStr string) error {
	if s.activeNpk == nil {
		return errors.New("no active NPK file loaded")
	}
	album := s.activeNpk.Albums[albumIndex]
	sprite := album.Sprites[spriteIndex]

	img, err := decodeBase64ToImage(pngBase64)
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}

	bits := npk.ARGB_8888
	switch colorBitsStr {
	case "ARGB_1555":
		bits = npk.ARGB_1555
	case "ARGB_4444":
		bits = npk.ARGB_4444
	}

	width := img.Bounds().Dx()
	height := img.Bounds().Dy()

	var pixelData []byte
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			encoded := npk.EncodePixelRGBA(c.R, c.G, c.B, c.A, bits)
			pixelData = append(pixelData, encoded...)
		}
	}

	sprite.Type = bits
	sprite.Width = int32(width)
	sprite.Height = int32(height)
	sprite.FrameWidth = int32(width)
	sprite.FrameHeight = int32(height)
	sprite.Data = pixelData
	sprite.CompressMode = npk.COMPRESS_ZLIB

	return nil
}

func (s *NpkService) AddSprite(albumIndex int, pngBase64 string, colorBitsStr string) error {
	if s.activeNpk == nil {
		return errors.New("no active NPK file loaded")
	}
	album := s.activeNpk.Albums[albumIndex]

	img, err := decodeBase64ToImage(pngBase64)
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}

	bits := npk.ARGB_8888
	switch colorBitsStr {
	case "ARGB_1555":
		bits = npk.ARGB_1555
	case "ARGB_4444":
		bits = npk.ARGB_4444
	}

	width := img.Bounds().Dx()
	height := img.Bounds().Dy()

	var pixelData []byte
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			encoded := npk.EncodePixelRGBA(c.R, c.G, c.B, c.A, bits)
			pixelData = append(pixelData, encoded...)
		}
	}

	newSprite := &npk.Sprite{
		Index:        len(album.Sprites),
		Type:         bits,
		CompressMode: npk.COMPRESS_ZLIB,
		Width:        int32(width),
		Height:       int32(height),
		FrameWidth:   int32(width),
		FrameHeight:  int32(height),
		X:            0,
		Y:            0,
		Data:         pixelData,
	}

	album.Sprites = append(album.Sprites, newSprite)
	album.Count = int32(len(album.Sprites))

	return nil
}

func (s *NpkService) DeleteSprite(albumIndex, spriteIndex int) error {
	if s.activeNpk == nil {
		return errors.New("no active NPK file loaded")
	}
	album := s.activeNpk.Albums[albumIndex]
	if spriteIndex < 0 || spriteIndex >= len(album.Sprites) {
		return fmt.Errorf("sprite index %d out of bounds", spriteIndex)
	}

	// Remove sprite
	album.Sprites = append(album.Sprites[:spriteIndex], album.Sprites[spriteIndex+1:]...)
	album.Count = int32(len(album.Sprites))

	// Re-index sprites
	for i, sprite := range album.Sprites {
		sprite.Index = i
	}

	return nil
}

func (s *NpkService) SaveActiveNpk() error {
	if s.activeNpk == nil {
		return errors.New("no active NPK file loaded")
	}

	app := application.Get()
	if app == nil {
		return errors.New("failed to get Wails application instance")
	}

	savePath, err := app.Dialog.SaveFile().
		SetMessage("Save DNF NPK File").
		SetFilename(filepath.Base(s.activeNpk.FilePath)).
		AddFilter("DNF NPK Files (*.NPK, *.npk)", "*.NPK;*.npk").
		PromptForSingleSelection()

	if err != nil {
		return err
	}
	if savePath == "" {
		return errors.New("no save path selected")
	}

	return s.activeNpk.Save(savePath)
}

func (s *NpkService) ExportSpriteToPNG(albumIndex, spriteIndex int) error {
	if s.activeNpk == nil {
		return errors.New("no active NPK file loaded")
	}
	album := s.activeNpk.Albums[albumIndex]
	sprite := album.Sprites[spriteIndex]

	app := application.Get()
	if app == nil {
		return errors.New("failed to get Wails application instance")
	}

	pngBytes, err := sprite.ConvertToPNG(album)
	if err != nil {
		return err
	}

	defaultFilename := fmt.Sprintf("%s_%d.png", strings.ReplaceAll(album.Path, "/", "_"), spriteIndex)
	savePath, err := app.Dialog.SaveFile().
		SetMessage("Export Sprite as PNG").
		SetFilename(defaultFilename).
		AddFilter("PNG Images (*.png)", "*.png").
		PromptForSingleSelection()

	if err != nil {
		return err
	}
	if savePath == "" {
		return nil // User cancelled
	}

	return os.WriteFile(savePath, pngBytes, 0644)
}

func decodeBase64ToImage(b64 string) (image.Image, error) {
	// Strip header if present
	if idx := strings.Index(b64, ","); idx != -1 {
		b64 = b64[idx+1:]
	}

	decoder := base64.NewDecoder(base64.StdEncoding, strings.NewReader(b64))
	img, err := png.Decode(decoder)
	if err != nil {
		return nil, err
	}

	return img, nil
}
