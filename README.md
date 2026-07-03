# DNF NPK 资源文件查看与编辑工具 (DNF NPK Editor)

这是一个专门针对《地下城与勇士》(DNF) 游戏资源包文件（`.NPK` 及其内部 `.IMG` 贴图文件）开发的桌面端可视化查看与编辑工具。本项目采用 **Go 语言 + Wails v3 框架 + 前端 Vue 3** 构建而成，界面设计为极具现代感的精致明亮风格（Light Theme）。

---

## 核心特性

- **双栏式 NPK 目录树管理**：支持一键选择游戏 `ImagePacks2` 目录，自动扫描并以首字母排序加载该目录下所有的 `.NPK` 资源包文件。用户可直接在软件左侧列表点选具体的 NPK，右侧即自动加载展示内部的 `.IMG` 分包，操作更加顺畅高效。
- **多种 IMG 文件版本兼容**：支持读取和重组游戏中的 `Ver 1`、`Ver 2`、`Ver 4`（带单调色板）和 `Ver 6`（带多调色板）等主流版本的 IMG 贴图集。
- **多种像素格式编解码**：
  - `ARGB_8888` (32位真彩色，BGRA 排列)
  - `ARGB_1555` (16位色，1位 Alpha 通道，解决写溢出溢色问题)
  - `ARGB_4444` (16位色，4位 Alpha 通道)
  - `LINK` (引用帧贴图重定向链接)
- **精致的中文化可视化交互**：
  - **全中文界面**：软件上的所有控制按钮、菜单、错误信息和操作提示已全部实现中文化。
  - **明亮现代 UI**：基于 UnoCSS 的高颜值明亮设计，带有精致的卡片阴影、圆角和焦点高亮，摆脱老旧工具暗沉粗糙的观感。
  - **双重侧栏结构**：最左侧为 NPK 文件名列表，中左侧为 IMG 分包列表，清晰的管理层次让修改体验大幅提升。
  - **坐标与尺寸编辑器**：可以直接在 Inspector 属性面板中微调每一帧贴图的 X/Y 偏移量和 Canvas 画布大小，在画布预览区实时呈现相对位置。
  - **PNG 替换与导出**：支持把任意帧导出为标准的透明 PNG 图片，或者上传一张透明 PNG 进行无损重构编码，自动根据目标格式（ARGB8888/1555/4444）重新进行像素深度压缩。
  - **帧操作与保存**：支持向 IMG 序列中追加帧贴图或删除无用帧贴图，自动重构索引。支持直接覆盖保存 NPK 原始文件，或选择“另存为”保存为新文件。

---

## 技术栈

### 后端 (Go)
- **Language**: Go 1.20+
- **Desktop Framework**: [Wails v3](https://v3.wails.io/) (Alpha 阶段，提供原生跨平台 WebView、文件对话框、菜单及 IPC 通信)
- **Algorithms**: Go 原生 zlib 压缩器、`image/png` 格式处理

### 前端 (Vite 8 + Vue 3)
- **Build Tool**: Vite 8
- **Core Framework**: Vue 3 (Composition API)
- **Router**: Vue Router 5
- **State Management**: Pinia 3
- **Styling Engine**: UnoCSS 66+ (使用原子化 CSS 类以获得极致的编译和渲染速度)
- **UI Component Library**: Naive UI (提供高颜值的轻量级组件，如数字输入框、选择器、全局提示等)
- **Icons**: Iconify Lucide 预设库
- **Language**: TypeScript 6

---

## 目录结构

```
├── pkg/
│   └── npk/                  # NPK 与 IMG 文件核心二进制编解码器
│       ├── coder.go          # NPK 整体解析、XOR 加密、SHA256 计算、保存逻辑
│       ├── img.go            # IMG 单包解包、贴图解码、像素转换（BGRA-RGBA）与压缩
│       ├── coder_test.go     # 包含完整覆盖读/写/替换流的单元测试和集成测试
├── frontend/                 # 前端 Vue 3 桌面端工程目录
│   ├── bindings/             # Wails 自动生成的 Go 方法前端 JS 桥接绑定
│   ├── src/
│   │   ├── store/
│   │   │   └── npk.ts        # 全局状态管理 Pinia Store (管理相册、帧列表及操作)
│   │   ├── router/
│   │   │   └── index.ts      # 路由配置
│   │   ├── views/
│   │   │   └── Editor.vue    # 主编辑器核心布局（侧栏列表、主网格、Inspector及预览画布）
│   │   ├── App.vue           # 根组件
│   │   └── main.ts           # 前端初始化入口
│   ├── uno.config.ts         # UnoCSS 全局精致明亮主题、配色及预设快捷方式配置
│   ├── vite.config.ts        # Vite 8 配置文件，集成了 Wails 运行时和 UnoCSS 插件
├── npkservice.go             # Wails 服务桥接类，定义暴露给前端的所有核心 Go 服务方法
├── main.go                   # 后端主程序入口，配置窗口属性（尺寸、透明效果、标题栏控制）
```

---

## 环境准备

开发或构建此项目，您需要在系统中安装以下环境：

1. **Go 语言环境** (Go 1.20 或更高版本)
2. **Node.js** 和 **pnpm** 包管理工具 (建议 pnpm 10.x / 11.x)
3. **Wails v3 CLI**。如果尚未安装，可执行：
   ```bash
   go install github.com/wailsapp/wails/v3/cmd/wails3@latest
   ```
   *注意：请确保 `wails3` 可执行文件在您的系统 `PATH` 环境变量中。*

---

## 运行与开发

### 1. 运行本地开发服务
在项目根目录下运行，此命令会并行编译 Go 后端并启动 Vite 前端热重载服务：
```bash
wails3 dev
```
前端代码有修改时会自动热更新，Go 核心逻辑修改时会自动增量构建并重启应用窗口。

### 2. 编译生产版本打包
在项目根目录下运行，此命令会打包前端静态资源并编译 Go，最终在根目录或特定平台路径生成生产环境的桌面客户端程序（在 macOS 下为 `.app` 包）：
```bash
wails3 build
```

---

## 运行测试

我们在 `pkg/npk/` 目录中实现了完整的测试逻辑，包括对实际游戏资源文件（如 `ImagePacks2/sprite_character_common.NPK`）的无损读取、保存还原测试，以及图片修改和校验逻辑。

可以使用以下命令运行：
```bash
go test -v ./pkg/npk/...
```

---

## 技术实现细节说明

### 1. XOR 路径混淆
NPK 包中的文件路径采用 XOR 加密进行存储。256 字节的密钥按如下算法填充生成：
```go
// 初始文本
"puchikon@neople dungeon and fighter "
// 之后循环填充
"DNF"
// 直到第 256 位写入零字符 (0x00) 结束。
```
写入和读取文件索引项时，均需使用该密钥对路径进行按字节 XOR 处理。

### 2. 目录校验和 (SHA256 Checksum)
NPK 会在索引块后存放一个 32 字节的校验和。该校验和计算自**截断为 17 的最大倍数后的索引块数据**：
$$\text{checksumLen} = (\text{indexDataLen} / 17) \times 17$$
使用 SHA256 算法计算这部分数据的哈希值，并在保存 NPK 时将其写入索引块的最末尾。

### 3. ARGB 像素转换公式
为了确保贴图还原无失真，本项目严格实现了 16 位像素深度的颜色转换，并修复了写回混淆的问题：
- **ARGB_1555**：读取时通过位移扩展为 8 位颜色通道；写回时严格限幅在 $[0, 31]$ 范围，避免数值溢出引发颜色突变。
- **ARGB_4444**：对低 4 位与高 4 位进行了精确的掩码和移位编码，解决了原 C# 方案中颜色通道错位溢出的 Bug。
