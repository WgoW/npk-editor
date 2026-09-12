package npk

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// buildTestAlbum 构造一个 Ver2 测试 Album：count 帧 4x4 纯色 ARGB_8888（COMPRESS_NONE，Data 为原始 BGRA）
func buildTestAlbum(path string, r, g, b byte, count int) *Album {
	album := &Album{Path: path, Version: Ver2}
	for i := 0; i < count; i++ {
		data := make([]byte, 4*4*4)
		for p := 0; p < len(data); p += 4 {
			data[p+0] = b // BGRA 顺序
			data[p+1] = g
			data[p+2] = r
			data[p+3] = 255
		}
		album.Sprites = append(album.Sprites, &Sprite{
			Index:        i,
			Type:         ARGB_8888,
			CompressMode: COMPRESS_NONE,
			Width:        4,
			Height:       4,
			FrameWidth:   4,
			FrameHeight:  4,
			Data:         data,
		})
	}
	album.Count = int32(len(album.Sprites))
	return album
}

// firstPixelRGB 返回 Album 首帧第一个像素的 (R, G, B)
func firstPixelRGB(t *testing.T, album *Album) (byte, byte, byte) {
	t.Helper()
	if len(album.Sprites) == 0 || len(album.Sprites[0].Data) < 4 {
		t.Fatalf("album %s 无可用帧数据", album.Path)
	}
	d := album.Sprites[0].Data
	return d[2], d[1], d[0] // BGRA → R, G, B
}

// saveTestNpk 构造并落盘一个测试 NPK 文件
func saveTestNpk(t *testing.T, path string, albums ...*Album) {
	t.Helper()
	f := &NpkFile{FilePath: path, Albums: albums}
	if err := f.Save(path); err != nil {
		t.Fatalf("保存 %s 失败: %v", path, err)
	}
}

// albumPayloads 按 路径→原始负载字节 返回文件中各分包的磁盘字节（不经过解码）
func albumPayloads(t *testing.T, npkPath string) map[string][]byte {
	t.Helper()
	data, err := os.ReadFile(npkPath)
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", npkPath, err)
	}
	f, err := OpenNpk(npkPath)
	if err != nil {
		t.Fatalf("打开 %s 失败: %v", npkPath, err)
	}
	out := make(map[string][]byte, len(f.Albums))
	for _, a := range f.Albums {
		end := int64(a.Offset) + int64(a.Length)
		if end > int64(len(data)) {
			t.Fatalf("%s 分包 %s 越界: offset=%d length=%d filesize=%d", npkPath, a.Path, a.Offset, a.Length, len(data))
		}
		out[a.Path] = append([]byte{}, data[a.Offset:end]...)
	}
	return out
}

// assertNpkHashValid 校验文件头哈希与当前索引一致
func assertNpkHashValid(t *testing.T, npkPath string) {
	t.Helper()
	data, err := os.ReadFile(npkPath)
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", npkPath, err)
	}
	if len(data) < 20 {
		t.Fatalf("%s 文件过小", npkPath)
	}
	count := binary.LittleEndian.Uint32(data[16:20])
	hashAt := 20 + int(count)*npkEntrySize
	if len(data) < hashAt+32 {
		t.Fatalf("%s 缺少哈希区", npkPath)
	}
	want := CompileHash(data[:hashAt])
	if !bytes.Equal(data[hashAt:hashAt+32], want) {
		t.Errorf("%s 头部哈希与索引不一致", npkPath)
	}
}

// TestSwapPathsRoundTrip 换名互换回环测试：
// 构造两个 NPK → 落盘 → 重新打开 → 互换两个分包的 Path → 保存 → 再打开，
// 断言路径互换、各自的贴图内容原封不动、未参与分包不受影响。
func TestSwapPathsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	pathA := filepath.Join(dir, "A.NPK")
	pathB := filepath.Join(dir, "B.NPK")

	saveTestNpk(t, pathA,
		buildTestAlbum("character/swordman/coat/red.img", 255, 0, 0, 2),
		buildTestAlbum("character/swordman/coat/green.img", 0, 255, 0, 1),
	)
	saveTestNpk(t, pathB,
		buildTestAlbum("character/fighter/coat/blue.img", 0, 0, 255, 3),
	)

	openedA, err := OpenNpk(pathA)
	if err != nil {
		t.Fatalf("打开 A 失败: %v", err)
	}
	openedB, err := OpenNpk(pathB)
	if err != nil {
		t.Fatalf("打开 B 失败: %v", err)
	}

	openedA.Albums[0].Path, openedB.Albums[0].Path = openedB.Albums[0].Path, openedA.Albums[0].Path

	if err := openedA.Save(pathA); err != nil {
		t.Fatalf("换名后保存 A 失败: %v", err)
	}
	if err := openedB.Save(pathB); err != nil {
		t.Fatalf("换名后保存 B 失败: %v", err)
	}

	finalA, err := OpenNpk(pathA)
	if err != nil {
		t.Fatalf("重新打开 A 失败: %v", err)
	}
	finalB, err := OpenNpk(pathB)
	if err != nil {
		t.Fatalf("重新打开 B 失败: %v", err)
	}

	if finalA.Albums[0].Path != "character/fighter/coat/blue.img" {
		t.Errorf("A[0] 路径应为 blue.img，实际 %s", finalA.Albums[0].Path)
	}
	if finalB.Albums[0].Path != "character/swordman/coat/red.img" {
		t.Errorf("B[0] 路径应为 red.img，实际 %s", finalB.Albums[0].Path)
	}
	if finalA.Albums[1].Path != "character/swordman/coat/green.img" {
		t.Errorf("A[1] 路径被意外修改: %s", finalA.Albums[1].Path)
	}

	r, g, b := firstPixelRGB(t, finalA.Albums[0])
	if r != 255 || g != 0 || b != 0 {
		t.Errorf("A[0] 内容应保持红色，实际 RGB(%d,%d,%d)", r, g, b)
	}
	r, g, b = firstPixelRGB(t, finalB.Albums[0])
	if r != 0 || g != 0 || b != 255 {
		t.Errorf("B[0] 内容应保持蓝色，实际 RGB(%d,%d,%d)", r, g, b)
	}
}

const (
	redPath   = "character/swordman/coat/red.img"
	greenPath = "character/swordman/coat/green.img"
	bluePath  = "character/fighter/coat/blue.img"
)

// TestSwapEntryPathsCrossFileToggle 跨文件互换的方向容错（前端“再次对调”依赖此行为）：
// 跨文件互换表现为“把 A 里的 redPath 改名为 bluePath”，因此同方向的第二次调用
// 会因 A 中已无 redPath 而落空——此时必须自动改按反方向执行，使同一对分包可来回对调；
// 对调回来后两个文件需逐字节复原。
func TestSwapEntryPathsCrossFileToggle(t *testing.T) {
	dir := t.TempDir()
	pathA := filepath.Join(dir, "A.NPK")
	pathB := filepath.Join(dir, "B.NPK")

	saveTestNpk(t, pathA, buildTestAlbum(redPath, 255, 0, 0, 2))
	saveTestNpk(t, pathB, buildTestAlbum(bluePath, 0, 0, 255, 3))

	originalA := afterFile(t, pathA)
	originalB := afterFile(t, pathB)

	// 第一次：正向互换（A 持有 redPath、B 持有 bluePath）
	if err := SwapEntryPaths(pathA, redPath, pathB, bluePath); err != nil {
		t.Fatalf("首次互换失败: %v", err)
	}
	swappedA := afterFile(t, pathA)
	// 第二次：同样的（文件, 路径）参数再调一次，应自动按反方向对调回来
	if err := SwapEntryPaths(pathA, redPath, pathB, bluePath); err != nil {
		t.Fatalf("再次对调（方向容错）失败: %v", err)
	}
	if !bytes.Equal(originalA, afterFile(t, pathA)) {
		t.Error("再次对调后 A 未逐字节还原")
	}
	if !bytes.Equal(originalB, afterFile(t, pathB)) {
		t.Error("再次对调后 B 未逐字节还原")
	}

	// 第三次：又回到互换态，验证可反复对调
	if err := SwapEntryPaths(pathA, redPath, pathB, bluePath); err != nil {
		t.Fatalf("第三次对调失败: %v", err)
	}
	if !bytes.Equal(swappedA, afterFile(t, pathA)) {
		t.Error("第三次对调后 A 未回到互换态")
	}

	// 两个方向都不成立时：回报找不到分包，且不写入任何字节
	beforeA := afterFile(t, pathA)
	beforeB := afterFile(t, pathB)
	err := SwapEntryPaths(pathA, "no/such.img", pathB, "no/such/other.img")
	var notFound *AlbumNotFoundError
	if !errors.As(err, &notFound) {
		t.Errorf("应回报 AlbumNotFoundError，实际 %v", err)
	}
	if !bytes.Equal(beforeA, afterFile(t, pathA)) || !bytes.Equal(beforeB, afterFile(t, pathB)) {
		t.Error("方向判定失败时不应写入任何字节")
	}
}

// TestSwapEntryPathsSameFileNotFound 同文件互换没有方向可言：分包不存在时直接失败。
func TestSwapEntryPathsSameFileNotFound(t *testing.T) {
	dir := t.TempDir()
	pathA := filepath.Join(dir, "A.NPK")
	saveTestNpk(t, pathA, buildTestAlbum(redPath, 255, 0, 0, 1))

	before := afterFile(t, pathA)
	err := SwapEntryPaths(pathA, redPath, pathA, "no/such.img")
	var notFound *AlbumNotFoundError
	if !errors.As(err, &notFound) {
		t.Errorf("应回报 AlbumNotFoundError，实际 %v", err)
	}
	if !bytes.Equal(before, afterFile(t, pathA)) {
		t.Error("失败时不应写入任何字节")
	}
}

// TestSwapEntryPathsCrossFile 跨文件换名互换：走字节级补丁入口，
// 断言路径互换、负载字节逐字不变、文件大小不变、哈希有效。
func TestSwapEntryPathsCrossFile(t *testing.T) {
	dir := t.TempDir()
	pathA := filepath.Join(dir, "A.NPK")
	pathB := filepath.Join(dir, "B.NPK")

	saveTestNpk(t, pathA,
		buildTestAlbum(redPath, 255, 0, 0, 2),
		buildTestAlbum(greenPath, 0, 255, 0, 1),
	)
	saveTestNpk(t, pathB,
		buildTestAlbum(bluePath, 0, 0, 255, 3),
	)

	bytesBeforeA, err := os.ReadFile(pathA)
	if err != nil {
		t.Fatal(err)
	}
	bytesBeforeB, err := os.ReadFile(pathB)
	if err != nil {
		t.Fatal(err)
	}
	beforeA := albumPayloads(t, pathA)
	beforeB := albumPayloads(t, pathB)

	if err := SwapEntryPaths(pathA, redPath, pathB, bluePath); err != nil {
		t.Fatalf("SwapEntryPaths 失败: %v", err)
	}

	finalA, err := OpenNpk(pathA)
	if err != nil {
		t.Fatalf("重新打开 A 失败: %v", err)
	}
	finalB, err := OpenNpk(pathB)
	if err != nil {
		t.Fatalf("重新打开 B 失败: %v", err)
	}

	if finalA.Albums[0].Path != bluePath {
		t.Errorf("A[0] 路径应为 blue.img，实际 %s", finalA.Albums[0].Path)
	}
	if finalA.Albums[1].Path != greenPath {
		t.Errorf("A[1] 路径被意外修改: %s", finalA.Albums[1].Path)
	}
	if finalB.Albums[0].Path != redPath {
		t.Errorf("B[0] 路径应为 red.img，实际 %s", finalB.Albums[0].Path)
	}

	// 负载字节必须逐字不变：新路径下的数据 == 互换前旧路径下的数据
	afterA := albumPayloads(t, pathA)
	afterB := albumPayloads(t, pathB)
	if !bytes.Equal(afterA[bluePath], beforeA[redPath]) {
		t.Error("A 中 blue.img 名下的负载字节与原 red.img 不一致")
	}
	if !bytes.Equal(afterA[greenPath], beforeA[greenPath]) {
		t.Error("A 中未参与的 green.img 负载字节发生变化")
	}
	if !bytes.Equal(afterB[redPath], beforeB[bluePath]) {
		t.Error("B 中 red.img 名下的负载字节与原 blue.img 不一致")
	}

	// 补丁只改索引与哈希：文件大小不变，哈希有效
	if len(bytesBeforeA) != len(afterFile(t, pathA)) {
		t.Error("A 文件大小发生变化")
	}
	if len(bytesBeforeB) != len(afterFile(t, pathB)) {
		t.Error("B 文件大小发生变化")
	}
	assertNpkHashValid(t, pathA)
	assertNpkHashValid(t, pathB)

	// 解码后内容仍正确：red 数据挂在 blue 名下
	r, g, b := firstPixelRGB(t, finalA.Albums[0])
	if r != 255 || g != 0 || b != 0 {
		t.Errorf("A[0]（现 blue.img 名下）应保持红色内容，实际 RGB(%d,%d,%d)", r, g, b)
	}
	r, g, b = firstPixelRGB(t, finalB.Albums[0])
	if r != 0 || g != 0 || b != 255 {
		t.Errorf("B[0]（现 red.img 名下）应保持蓝色内容，实际 RGB(%d,%d,%d)", r, g, b)
	}
}

func afterFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", path, err)
	}
	return data
}

// TestSwapEntryPathsSameFile 同文件内换名互换：路径互换、负载字节随名称迁移、其余不受影响
func TestSwapEntryPathsSameFile(t *testing.T) {
	dir := t.TempDir()
	pathA := filepath.Join(dir, "A.NPK")

	saveTestNpk(t, pathA,
		buildTestAlbum(redPath, 255, 0, 0, 2),
		buildTestAlbum(greenPath, 0, 255, 0, 1),
	)
	before := albumPayloads(t, pathA)

	if err := SwapEntryPaths(pathA, redPath, pathA, greenPath); err != nil {
		t.Fatalf("SwapEntryPaths 失败: %v", err)
	}

	finalA, err := OpenNpk(pathA)
	if err != nil {
		t.Fatalf("重新打开 A 失败: %v", err)
	}
	if finalA.Albums[0].Path != greenPath {
		t.Errorf("A[0] 路径应为 green.img，实际 %s", finalA.Albums[0].Path)
	}
	if finalA.Albums[1].Path != redPath {
		t.Errorf("A[1] 路径应为 red.img，实际 %s", finalA.Albums[1].Path)
	}

	after := albumPayloads(t, pathA)
	if !bytes.Equal(after[greenPath], before[redPath]) {
		t.Error("green.img 名下的负载字节应等于原 red.img 数据")
	}
	if !bytes.Equal(after[redPath], before[greenPath]) {
		t.Error("red.img 名下的负载字节应等于原 green.img 数据")
	}
	assertNpkHashValid(t, pathA)
}

// TestSwapEntryPathsGuards 校验各类非法互换被正确拒绝，且拒绝时文件字节不发生任何变化
func TestSwapEntryPathsGuards(t *testing.T) {
	dir := t.TempDir()
	pathA := filepath.Join(dir, "A.NPK")
	pathB := filepath.Join(dir, "B.NPK")

	saveTestNpk(t, pathA,
		buildTestAlbum(redPath, 255, 0, 0, 1),
		buildTestAlbum(greenPath, 0, 255, 0, 1),
	)
	saveTestNpk(t, pathB,
		buildTestAlbum(bluePath, 0, 0, 255, 1),
		buildTestAlbum(greenPath, 10, 10, 10, 1), // 与 A 中 green 同名，用于构造冲突
	)

	origA := afterFile(t, pathA)
	origB := afterFile(t, pathB)

	assertUnchanged := func() {
		t.Helper()
		if !bytes.Equal(afterFile(t, pathA), origA) {
			t.Error("校验失败后 A 文件字节发生了变化")
		}
		if !bytes.Equal(afterFile(t, pathB), origB) {
			t.Error("校验失败后 B 文件字节发生了变化")
		}
	}

	// 1. 路径不存在
	if err := SwapEntryPaths(pathA, "no/such.img", pathB, bluePath); err == nil {
		t.Error("路径不存在应报错")
	}
	assertUnchanged()

	// 2. 同一文件同一路径（自我互换）
	if err := SwapEntryPaths(pathA, redPath, pathA, redPath); err == nil {
		t.Error("同一分包自我互换应报错")
	}
	assertUnchanged()

	// 3. 跨文件重复路径：A 的 green ↔ B 的 blue 会使 green.img 进入 B，
	//    与 B 中已有的 green.img 冲突
	if err := SwapEntryPaths(pathA, greenPath, pathB, bluePath); err == nil {
		t.Error("互换将产生重复路径时应报错")
	}
	// 且必须先校验后写入：A 不能被改了一半
	assertUnchanged()

	// 4. 文件不存在
	if err := SwapEntryPaths(filepath.Join(dir, "missing.NPK"), redPath, pathB, bluePath); err == nil {
		t.Error("文件不存在应报错")
	}
	assertUnchanged()
}
