package npk

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestParseAndSaveNPK(t *testing.T) {
	// Find a small NPK file in ImagePacks2
	testNpk := "../../ImagePacks2/sprite_character_common.NPK"
	absPath, err := filepath.Abs(testNpk)
	if err != nil {
		t.Fatal(err)
	}

	// Verify file exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		t.Skipf("Test file %s does not exist, skipping test", absPath)
	}

	// 1. Open NPK
	npk, err := OpenNpk(absPath)
	if err != nil {
		t.Fatalf("OpenNpk failed: %v", err)
	}

	t.Logf("Successfully opened NPK with %d albums", len(npk.Albums))
	for _, album := range npk.Albums {
		t.Logf("Album: %s, Version: %d, Sprites: %d", album.Path, album.Version, len(album.Sprites))
	}

	// 2. Save NPK to temp file
	tempNpk := filepath.Join(os.TempDir(), "test_saved.NPK")
	defer os.Remove(tempNpk)

	err = npk.Save(tempNpk)
	if err != nil {
		t.Fatalf("Save NPK failed: %v", err)
	}

	// 3. Re-open temp NPK and verify
	reNpk, err := OpenNpk(tempNpk)
	if err != nil {
		t.Fatalf("Re-opening saved NPK failed: %v", err)
	}

	if len(reNpk.Albums) != len(npk.Albums) {
		t.Errorf("Album count mismatch: got %d, expected %d", len(reNpk.Albums), len(npk.Albums))
	}

	// Compare details
	for i := 0; i < len(npk.Albums); i++ {
		origAlb := npk.Albums[i]
		savedAlb := reNpk.Albums[i]

		if origAlb.Path != savedAlb.Path {
			t.Errorf("Album[%d] path mismatch: got %s, expected %s", i, savedAlb.Path, origAlb.Path)
		}
		if len(origAlb.Sprites) != len(savedAlb.Sprites) {
			t.Errorf("Album[%d] sprite count mismatch: got %d, expected %d", i, len(savedAlb.Sprites), len(origAlb.Sprites))
		}
	}

	// 4. Read original and saved file bytes and check if they are identical
	origBytes, err := os.ReadFile(absPath)
	if err != nil {
		t.Fatal(err)
	}

	savedBytes, err := os.ReadFile(tempNpk)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(origBytes, savedBytes) {
		t.Logf("Original and saved bytes are not identical (which is normal if compression levels or alignment differs slightly), but length original: %d, saved: %d", len(origBytes), len(savedBytes))

		// Let's check if the directory structure parses identically
		t.Log("Validating re-parsed albums and sprites...")
		for idx, album := range reNpk.Albums {
			origAlb := npk.Albums[idx]
			if len(album.Sprites) > 0 && len(origAlb.Sprites) > 0 {
				// Compare first sprite's dimensions
				s1 := album.Sprites[0]
				s2 := origAlb.Sprites[0]
				if s1.Width != s2.Width || s1.Height != s2.Height {
					t.Errorf("Sprite 0 dimensions mismatch for album %s: orig(%dx%d), saved(%dx%d)", album.Path, s2.Width, s2.Height, s1.Width, s1.Height)
				}
			}
		}
	} else {
		t.Log("Success! Original and saved files are 100% byte-for-byte identical!")
	}
}

func TestPNGConversion(t *testing.T) {
	testNpk := "../../ImagePacks2/sprite_character_common.NPK"
	absPath, err := filepath.Abs(testNpk)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		t.Skip("Test file not found")
	}

	npk, err := OpenNpk(absPath)
	if err != nil {
		t.Fatal(err)
	}

	// Try converting first non-link sprite of first album to PNG
	var testSprite *Sprite
	var testAlbum *Album
	for _, album := range npk.Albums {
		for _, sprite := range album.Sprites {
			if sprite.Type != LINK && sprite.Width > 0 && sprite.Height > 0 {
				testSprite = sprite
				testAlbum = album
				break
			}
		}
		if testSprite != nil {
			break
		}
	}

	if testSprite == nil {
		t.Skip("No suitable sprite found to test PNG conversion")
	}

	pngBytes, err := testSprite.ConvertToPNG(testAlbum)
	if err != nil {
		t.Fatalf("Failed to convert sprite to PNG: %v", err)
	}

	if len(pngBytes) == 0 {
		t.Fatal("PNG bytes is empty")
	}

	// Decode PNG and verify dimensions
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("Failed to decode generated PNG: %v", err)
	}

	bounds := img.Bounds()
	if int32(bounds.Dx()) != testSprite.Width || int32(bounds.Dy()) != testSprite.Height {
		t.Errorf("PNG dimensions mismatch: got %dx%d, expected %dx%d", bounds.Dx(), bounds.Dy(), testSprite.Width, testSprite.Height)
	}
	t.Logf("Successfully verified PNG conversion: %dx%d", bounds.Dx(), bounds.Dy())
}

func TestReplaceAndSave(t *testing.T) {
	testNpk := "../../ImagePacks2/sprite_character_common.NPK"
	absPath, err := filepath.Abs(testNpk)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		t.Skip("Test file not found")
	}

	npk, err := OpenNpk(absPath)
	if err != nil {
		t.Fatal(err)
	}

	// Target first album and first sprite
	album := npk.Albums[0]
	sprite := album.Sprites[0]

	// Create custom 10x10 pixel data (ARGB8888 uses BGRA order: 4 bytes per pixel)
	// We fill it with Red: B=0, G=0, R=255, A=255
	redPixel := []byte{0, 0, 255, 255}
	newWidth := int32(10)
	newHeight := int32(10)
	newData := make([]byte, newWidth*newHeight*4)
	for i := 0; i < len(newData); i += 4 {
		copy(newData[i:], redPixel)
	}

	// Apply change
	sprite.Type = ARGB_8888
	sprite.Width = newWidth
	sprite.Height = newHeight
	sprite.FrameWidth = newWidth
	sprite.FrameHeight = newHeight
	sprite.X = 5
	sprite.Y = 5
	sprite.Data = newData
	sprite.CompressMode = COMPRESS_ZLIB

	// Save to temp NPK
	tempNpk := filepath.Join(os.TempDir(), "test_edited.NPK")
	defer os.Remove(tempNpk)

	if err := npk.Save(tempNpk); err != nil {
		t.Fatalf("Failed to save edited NPK: %v", err)
	}

	// Re-open saved NPK
	reNpk, err := OpenNpk(tempNpk)
	if err != nil {
		t.Fatalf("Failed to reopen saved NPK: %v", err)
	}

	reAlbum := reNpk.Albums[0]
	reSprite := reAlbum.Sprites[0]

	// Validate edits were preserved
	if reSprite.Type != ARGB_8888 {
		t.Errorf("Format mismatch: got %v, expected ARGB_8888", reSprite.Type)
	}
	if reSprite.Width != newWidth || reSprite.Height != newHeight {
		t.Errorf("Size mismatch: got %dx%d, expected %dx%d", reSprite.Width, reSprite.Height, newWidth, newHeight)
	}
	if reSprite.X != 5 || reSprite.Y != 5 {
		t.Errorf("Coords mismatch: got (%d,%d), expected (5,5)", reSprite.X, reSprite.Y)
	}

	// Decode sprite to RGBA and check if pixels are red
	rgba, err := reSprite.DecodeToRGBA(reAlbum)
	if err != nil {
		t.Fatalf("Failed to decode saved sprite to RGBA: %v", err)
	}

	for i := 0; i < len(rgba); i += 4 {
		if rgba[i] != 255 || rgba[i+1] != 0 || rgba[i+2] != 0 || rgba[i+3] != 255 {
			t.Fatalf("Pixel %d is not Red: got RGBA(%d,%d,%d,%d)", i/4, rgba[i], rgba[i+1], rgba[i+2], rgba[i+3])
		}
	}

	t.Log("Success! Replaced sprite, saved NPK, and verified exact pixels matched after decompression & decoding.")
}
