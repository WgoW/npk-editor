package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"npk-editor/pkg/npk"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type SwapHistoryEntry struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	// NpkFile 为旧版单文件字段，保留以兼容历史记录；新版使用 NpkFileA/NpkFileB
	NpkFile  string `json:"npkFile,omitempty"`
	NpkFileA string `json:"npkFileA,omitempty"`
	NpkFileB string `json:"npkFileB,omitempty"`
	PathA    string `json:"pathA"`
	PathB    string `json:"pathB"`
}

// normalizeSwapEntry 补全双文件字段，使旧版单文件记录也能按统一的 A/B 文件读取
func normalizeSwapEntry(e *SwapHistoryEntry) {
	if e.NpkFileA == "" {
		e.NpkFileA = e.NpkFile
	}
	if e.NpkFileB == "" {
		e.NpkFileB = e.NpkFile
	}
	if e.NpkFile == "" {
		e.NpkFile = e.NpkFileA
	}
}

type AppConfig struct {
	LastDirectory string              `json:"lastDirectory"`
	NpkTags       map[string][]string `json:"npkTags"`
	SwapHistory   []SwapHistoryEntry  `json:"swapHistory"`
}

func getConfigFile() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	appConfigDir := filepath.Join(configDir, "npk-editor")
	if err := os.MkdirAll(appConfigDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(appConfigDir, "config.json"), nil
}

type NpkService struct {
	activeNpk    *npk.NpkFile
	npkDirectory string
	npkFiles     []string
}

type AlbumInfo struct {
	Index   int      `json:"index"`
	Path    string   `json:"path"`
	Size    uint32   `json:"size"`
	Version string   `json:"version"`
	Tags    []string `json:"tags"`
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

// SelectNpkDirectory 弹出选择目录对话框，并扫描其中所有的 NPK 文件
func (s *NpkService) SelectNpkDirectory() ([]string, error) {
	app := application.Get()
	if app == nil {
		return nil, errors.New("无法获取 Wails 应用实例")
	}

	dir, err := app.Dialog.OpenFile().
		CanChooseDirectories(true).
		CanChooseFiles(false).
		SetTitle("选择 DNF ImagePacks2 目录").
		PromptForSingleSelection()

	if err != nil {
		return nil, err
	}
	if dir == "" {
		return nil, errors.New("未选择目录")
	}

	return s.ScanNpkDirectory(dir)
}

// ScanNpkDirectory 扫描指定目录中的 NPK 文件
func (s *NpkService) ScanNpkDirectory(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败: %w", err)
	}

	var npkFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(strings.ToLower(name), ".npk") {
			npkFiles = append(npkFiles, name)
		}
	}

	sort.Strings(npkFiles)

	s.npkDirectory = dir
	s.npkFiles = npkFiles

	// 保存目录至配置文件，以便下次启动自动打开
	if cfgFile, err := getConfigFile(); err == nil {
		cfg := AppConfig{LastDirectory: dir}
		if data, err := json.Marshal(cfg); err == nil {
			_ = os.WriteFile(cfgFile, data, 0644)
		}
	}

	return npkFiles, nil
}

// GetLastDirectory 获取上次成功加载的 NPK 目录路径（若该目录仍存在）
func (s *NpkService) GetLastDirectory() (string, error) {
	cfgFile, err := getConfigFile()
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(cfgFile); os.IsNotExist(err) {
		return "", nil // 尚无配置
	}
	data, err := os.ReadFile(cfgFile)
	if err != nil {
		return "", err
	}
	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", err
	}
	if cfg.LastDirectory != "" {
		if fi, err := os.Stat(cfg.LastDirectory); err == nil && fi.IsDir() {
			return cfg.LastDirectory, nil
		}
	}
	return "", nil
}

// OpenNpkByBasename 通过文件名打开选择目录中的 NPK 文件
func (s *NpkService) OpenNpkByBasename(basename string) ([]AlbumInfo, error) {
	if s.npkDirectory == "" {
		return nil, errors.New("尚未选择 NPK 目录")
	}
	fullPath := filepath.Join(s.npkDirectory, basename)
	return s.OpenNpk(fullPath)
}

// OpenNpk 打开指定路径的 NPK 文件
func (s *NpkService) OpenNpk(path string) ([]AlbumInfo, error) {
	npkFile, err := npk.OpenNpk(path)
	if err != nil {
		return nil, fmt.Errorf("打开 NPK 文件失败: %w", err)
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
			Tags:    GetAlbumTags(album.Path),
		}
	}

	return infos, nil
}

// GetSprites 获取指定分包（Album）的贴图序列
func (s *NpkService) GetSprites(albumIndex int) ([]SpriteInfo, error) {
	if s.activeNpk == nil {
		return nil, errors.New("未加载任何活跃的 NPK 文件")
	}
	if albumIndex < 0 || albumIndex >= len(s.activeNpk.Albums) {
		return nil, fmt.Errorf("相册索引 %d 越界", albumIndex)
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

// UpdateSpriteCoords 更新贴图偏移坐标
func (s *NpkService) UpdateSpriteCoords(albumIndex, spriteIndex int, x, y int32) error {
	if s.activeNpk == nil {
		return errors.New("未加载任何活跃的 NPK 文件")
	}
	if albumIndex < 0 || albumIndex >= len(s.activeNpk.Albums) {
		return fmt.Errorf("相册索引 %d 越界", albumIndex)
	}
	album := s.activeNpk.Albums[albumIndex]
	if spriteIndex < 0 || spriteIndex >= len(album.Sprites) {
		return fmt.Errorf("贴图帧索引 %d 越界", spriteIndex)
	}

	sprite := album.Sprites[spriteIndex]
	sprite.X = x
	sprite.Y = y
	return nil
}

// UpdateSpriteFrameSize 更新画布尺寸
func (s *NpkService) UpdateSpriteFrameSize(albumIndex, spriteIndex int, frameWidth, frameHeight int32) error {
	if s.activeNpk == nil {
		return errors.New("未加载任何活跃的 NPK 文件")
	}
	if albumIndex < 0 || albumIndex >= len(s.activeNpk.Albums) {
		return fmt.Errorf("相册索引 %d 越界", albumIndex)
	}
	album := s.activeNpk.Albums[albumIndex]
	if spriteIndex < 0 || spriteIndex >= len(album.Sprites) {
		return fmt.Errorf("贴图帧索引 %d 越界", spriteIndex)
	}

	sprite := album.Sprites[spriteIndex]
	sprite.FrameWidth = frameWidth
	sprite.FrameHeight = frameHeight
	return nil
}

// ReplaceSprite 替换单帧贴图内容
func (s *NpkService) ReplaceSprite(albumIndex, spriteIndex int, pngBase64 string, colorBitsStr string) error {
	if s.activeNpk == nil {
		return errors.New("未加载任何活跃的 NPK 文件")
	}
	album := s.activeNpk.Albums[albumIndex]
	sprite := album.Sprites[spriteIndex]

	img, err := decodeBase64ToImage(pngBase64)
	if err != nil {
		return fmt.Errorf("解码图片失败: %w", err)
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

// AddSprite 追加一帧贴图
func (s *NpkService) AddSprite(albumIndex int, pngBase64 string, colorBitsStr string) error {
	if s.activeNpk == nil {
		return errors.New("未加载任何活跃的 NPK 文件")
	}
	album := s.activeNpk.Albums[albumIndex]

	img, err := decodeBase64ToImage(pngBase64)
	if err != nil {
		return fmt.Errorf("解码图片失败: %w", err)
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

// DeleteSprite 删除一帧贴图
func (s *NpkService) DeleteSprite(albumIndex, spriteIndex int) error {
	if s.activeNpk == nil {
		return errors.New("未加载任何活跃的 NPK 文件")
	}
	album := s.activeNpk.Albums[albumIndex]
	if spriteIndex < 0 || spriteIndex >= len(album.Sprites) {
		return fmt.Errorf("贴图帧索引 %d 越界", spriteIndex)
	}

	album.Sprites = append(album.Sprites[:spriteIndex], album.Sprites[spriteIndex+1:]...)
	album.Count = int32(len(album.Sprites))

	for i, sprite := range album.Sprites {
		sprite.Index = i
	}

	return nil
}

// SwapAlbumPaths 外观双向替换（换名互换）：只修改两个分包在各自 NPK 索引表中的路径，
// 采用字节级原地补丁——仅改写两个索引条目的 256 字节加密路径并重算头部哈希，
// 像素数据逐字保留、不做任何重编码，因此对任意 IMG 版本（含 Ver5）都是无损的。
// 支持同一文件内互换（npkA == npkB）与跨 NPK 文件互换，成功后即已落盘。
// 定位方式为 (NPK 文件名, IMG 路径)，路径稳定、不依赖索引顺序，历史记录重放可直接复用。
// 互换自逆：同一对分包重复对调即来回切换（撤回/重做），执行方向由文件当前状态自动判定，
// 因此历史记录里的 (文件, 路径) 组合可以反复重放而不必关心它记录的是哪一次方向。
func (s *NpkService) SwapAlbumPaths(npkA, pathA, npkB, pathB string) error {
	if s.npkDirectory == "" {
		return errors.New("尚未选择 NPK 目录")
	}
	if npkA == "" || npkB == "" {
		return errors.New("未指定参与互换的 NPK 文件")
	}
	if npkA == npkB && pathA == pathB {
		return errors.New("两个换点完全相同，无需互换")
	}
	if !s.hasNpkFile(npkA) {
		return fmt.Errorf("当前目录中不存在 NPK 文件：%s", npkA)
	}
	if !s.hasNpkFile(npkB) {
		return fmt.Errorf("当前目录中不存在 NPK 文件：%s", npkB)
	}

	fullA := filepath.Join(s.npkDirectory, npkA)
	fullB := filepath.Join(s.npkDirectory, npkB)
	if err := npk.SwapEntryPaths(fullA, pathA, fullB, pathB); err != nil {
		return err
	}

	// 若当前活跃文件涉及互换，仅同步内存中的路径与磁盘一致，不丢失未保存的编辑。
	// 实际执行方向由 SwapEntryPaths 依据文件当前状态判定，因此这里用对称映射 pathA↔pathB：
	// 无论按哪个方向落地，参与改名的只有文件中确实存在的那个路径，映射结果都与磁盘一致。
	repl := map[string]string{pathA: pathB, pathB: pathA}
	s.syncActivePaths(fullA, repl)
	if fullA != fullB {
		s.syncActivePaths(fullB, repl)
	}
	return nil
}

// syncActivePaths 将活跃文件中与磁盘补丁一致的旧路径替换为新路径
func (s *NpkService) syncActivePaths(fullPath string, repl map[string]string) {
	if s.activeNpk == nil || s.activeNpk.FilePath != fullPath {
		return
	}
	for _, album := range s.activeNpk.Albums {
		if newPath, ok := repl[album.Path]; ok {
			album.Path = newPath
		}
	}
	for _, entry := range s.activeNpk.Entries {
		if newPath, ok := repl[entry.Path]; ok {
			entry.Path = newPath
		}
	}
}

// hasNpkFile 判断给定文件名是否在当前扫描到的 NPK 列表中
func (s *NpkService) hasNpkFile(basename string) bool {
	for _, name := range s.npkFiles {
		if name == basename {
			return true
		}
	}
	return false
}

// SaveActiveNpk 直接保存（覆盖原文件）
func (s *NpkService) SaveActiveNpk() error {
	if s.activeNpk == nil {
		return errors.New("未加载任何活跃的 NPK 文件")
	}
	return s.activeNpk.Save(s.activeNpk.FilePath)
}

// SaveActiveNpkAs 另存为 NPK 文件
func (s *NpkService) SaveActiveNpkAs() error {
	if s.activeNpk == nil {
		return errors.New("未加载任何活跃的 NPK 文件")
	}

	app := application.Get()
	if app == nil {
		return errors.New("无法获取 Wails 应用实例")
	}

	savePath, err := app.Dialog.SaveFile().
		SetMessage("另存为 DNF NPK 文件").
		SetFilename(filepath.Base(s.activeNpk.FilePath)).
		AddFilter("DNF NPK Files (*.NPK, *.npk)", "*.NPK;*.npk").
		PromptForSingleSelection()

	if err != nil {
		return err
	}
	if savePath == "" {
		return errors.New("未选择保存路径")
	}

	return s.activeNpk.Save(savePath)
}

// ExportSpriteToPNG 导出贴图为 PNG
func (s *NpkService) ExportSpriteToPNG(albumIndex, spriteIndex int) error {
	if s.activeNpk == nil {
		return errors.New("未加载任何活跃的 NPK 文件")
	}
	album := s.activeNpk.Albums[albumIndex]
	sprite := album.Sprites[spriteIndex]

	app := application.Get()
	if app == nil {
		return errors.New("无法获取 Wails 应用实例")
	}

	pngBytes, err := sprite.ConvertToPNG(album)
	if err != nil {
		return fmt.Errorf("转换为 PNG 字节流失败: %w", err)
	}

	defaultFilename := fmt.Sprintf("%s_%d.png", strings.ReplaceAll(album.Path, "/", "_"), spriteIndex)
	savePath, err := app.Dialog.SaveFile().
		SetMessage("导出帧贴图为 PNG").
		SetFilename(defaultFilename).
		AddFilter("PNG 图像 (*.png)", "*.png").
		PromptForSingleSelection()

	if err != nil {
		return err
	}
	if savePath == "" {
		return nil
	}

	return os.WriteFile(savePath, pngBytes, 0644)
}

// GetAlbumTags 根据内部 IMG 路径匹配生成对应的描述标签 (中文化)
func GetAlbumTags(path string) []string {
	var tags []string
	pathLower := strings.ToLower(path)

	// 1. 角色大类判定
	if strings.Contains(pathLower, "character/swordman") || strings.Contains(pathLower, "swordman_") {
		tags = append(tags, "鬼剑士")
	} else if strings.Contains(pathLower, "character/fighter") || strings.Contains(pathLower, "fighter_") {
		tags = append(tags, "格斗家")
	} else if strings.Contains(pathLower, "character/gunner") || strings.Contains(pathLower, "gunner_") {
		tags = append(tags, "神枪手")
	} else if strings.Contains(pathLower, "character/mage") || strings.Contains(pathLower, "mage_") {
		tags = append(tags, "魔法师")
	} else if strings.Contains(pathLower, "character/priest") || strings.Contains(pathLower, "priest_") {
		tags = append(tags, "圣职者")
	}

	// 2. 部位装扮分类
	if strings.Contains(pathLower, "/hair") {
		tags = append(tags, "发型")
	} else if strings.Contains(pathLower, "/coat") {
		tags = append(tags, "上衣")
	} else if strings.Contains(pathLower, "/pants") {
		tags = append(tags, "下装")
	} else if strings.Contains(pathLower, "/shoes") {
		tags = append(tags, "鞋子")
	} else if strings.Contains(pathLower, "/belt") {
		tags = append(tags, "腰带")
	} else if strings.Contains(pathLower, "/neck") {
		tags = append(tags, "胸部/面部")
	} else if strings.Contains(pathLower, "/cap") {
		tags = append(tags, "帽子")
	} else if strings.Contains(pathLower, "/face") {
		tags = append(tags, "脸部")
	} else if strings.Contains(pathLower, "/skin") {
		tags = append(tags, "皮肤")
	} else if strings.Contains(pathLower, "weapon") {
		tags = append(tags, "武器外观")
	} else if strings.Contains(pathLower, "effect") {
		tags = append(tags, "技能/转职特效")
	}

	// 3. 细分职业 / 初始默认标识
	if strings.Contains(pathLower, "0000a.img") || strings.Contains(pathLower, "0000.img") ||
		strings.Contains(pathLower, "0001a.img") || strings.Contains(pathLower, "0001.img") {
		tags = append(tags, "默认初始")
	}
	if strings.Contains(pathLower, "wmaster") || strings.Contains(pathLower, "hand_white") || strings.Contains(pathLower, "swordman/effect/wmaster") {
		tags = append(tags, "剑魂(白手)")
	} else if strings.Contains(pathLower, "berserker") || strings.Contains(pathLower, "eye_red") {
		tags = append(tags, "狂战士(红眼)")
	} else if strings.Contains(pathLower, "ghost") || strings.Contains(pathLower, "arm_ghost") {
		tags = append(tags, "鬼泣")
	} else if strings.Contains(pathLower, "asura") {
		tags = append(tags, "阿修罗")
	}

	if strings.Contains(pathLower, "growtype") {
		tags = append(tags, "转职职业标志")
	}

	return tags
}

func decodeBase64ToImage(b64 string) (image.Image, error) {
	if idx := strings.Index(b64, ","); idx != -1 {
		b64 = b64[idx+1:]
	}

	decoder := base64.NewDecoder(base64.StdEncoding, strings.NewReader(b64))
	img, err := png.Decode(decoder)
	if err != nil {
		return nil, fmt.Errorf("PNG解码失败: %w", err)
	}

	return img, nil
}

// SetNpkTags 设置指定 NPK 文件的自定义标签，并持久化保存
func (s *NpkService) SetNpkTags(filename string, tags []string) error {
	cfgFile, err := getConfigFile()
	if err != nil {
		return err
	}

	var cfg AppConfig
	if _, err := os.Stat(cfgFile); err == nil {
		if data, err := os.ReadFile(cfgFile); err == nil {
			_ = json.Unmarshal(data, &cfg)
		}
	}

	if cfg.NpkTags == nil {
		cfg.NpkTags = make(map[string][]string)
	}

	if len(tags) == 0 {
		delete(cfg.NpkTags, filename)
	} else {
		cfg.NpkTags[filename] = tags
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(cfgFile, data, 0644)
}

// GetNpkTagsMap 获取所有已设置的 NPK 文件自定义标签映射表
func (s *NpkService) GetNpkTagsMap() (map[string][]string, error) {
	cfgFile, err := getConfigFile()
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(cfgFile); os.IsNotExist(err) {
		return make(map[string][]string), nil
	}

	data, err := os.ReadFile(cfgFile)
	if err != nil {
		return nil, err
	}

	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if cfg.NpkTags == nil {
		return make(map[string][]string), nil
	}

	return cfg.NpkTags, nil
}

// loadConfig 读取完整配置
func loadConfig() (AppConfig, error) {
	var cfg AppConfig
	cfgFile, err := getConfigFile()
	if err != nil {
		return cfg, err
	}
	if _, err := os.Stat(cfgFile); os.IsNotExist(err) {
		return cfg, nil
	}
	data, err := os.ReadFile(cfgFile)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// saveConfig 保存完整配置
func saveConfig(cfg AppConfig) error {
	cfgFile, err := getConfigFile()
	if err != nil {
		return err
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(cfgFile, data, 0644)
}

// GetSwapHistory 获取所有外观替换历史记录（旧版单文件记录会被补全为 A/B 双文件字段）
func (s *NpkService) GetSwapHistory() ([]SwapHistoryEntry, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	if cfg.SwapHistory == nil {
		return []SwapHistoryEntry{}, nil
	}
	for i := range cfg.SwapHistory {
		normalizeSwapEntry(&cfg.SwapHistory[i])
	}
	return cfg.SwapHistory, nil
}

// AddSwapHistoryEntry 追加一条替换历史记录
func (s *NpkService) AddSwapHistoryEntry(entry SwapHistoryEntry) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if cfg.SwapHistory == nil {
		cfg.SwapHistory = []SwapHistoryEntry{}
	}
	// 最多保留 200 条，防止无限膨胀
	cfg.SwapHistory = append([]SwapHistoryEntry{entry}, cfg.SwapHistory...)
	if len(cfg.SwapHistory) > 200 {
		cfg.SwapHistory = cfg.SwapHistory[:200]
	}
	return saveConfig(cfg)
}

// DeleteSwapHistoryEntry 删除指定 id 的历史记录
func (s *NpkService) DeleteSwapHistoryEntry(id string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	filtered := make([]SwapHistoryEntry, 0, len(cfg.SwapHistory))
	for _, e := range cfg.SwapHistory {
		if e.ID != id {
			filtered = append(filtered, e)
		}
	}
	cfg.SwapHistory = filtered
	return saveConfig(cfg)
}

// ClearSwapHistory 清空全部替换历史
func (s *NpkService) ClearSwapHistory() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	cfg.SwapHistory = []SwapHistoryEntry{}
	return saveConfig(cfg)
}
