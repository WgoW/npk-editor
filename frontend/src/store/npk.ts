import { defineStore } from 'pinia';
import { OpenNpk, GetSprites, SaveActiveNpk, SaveActiveNpkAs, ExportSpriteToPNG, ReplaceSprite, AddSprite, DeleteSprite, UpdateSpriteCoords, UpdateSpriteFrameSize, SelectNpkDirectory, OpenNpkByBasename, SwapAlbumPaths, GetLastDirectory, ScanNpkDirectory, GetNpkTagsMap, SetNpkTags, GetSwapHistory, AddSwapHistoryEntry, DeleteSwapHistoryEntry, ClearSwapHistory } from '../../bindings/npk-editor/npkservice';

export interface AlbumInfo {
  index: number;
  path: string;
  size: number;
  version: string;
  tags?: string[] | null;
}

export interface SpriteInfo {
  index: number;
  type: string;
  targetIndex: number;
  compressMode: string;
  width: number;
  height: number;
  x: number;
  y: number;
  frameWidth: number;
  frameHeight: number;
  preview?: string; // base64 data URL
}

export interface SwapHistoryEntry {
  id: string;
  timestamp: string;
  npkFile?: string;   // 旧版单文件字段，兼容历史记录
  npkFileA?: string;
  npkFileB?: string;
  pathA: string;
  pathB: string;
}

export const useNpkStore = defineStore('npk', {
  state: () => ({
    npkFiles: [] as string[],
    selectedNpkFilename: '',
    albums: [] as AlbumInfo[],
    selectedAlbumIndex: -1,
    sprites: [] as SpriteInfo[],
    selectedSpriteIndex: -1,
    loading: false,
    error: null as string | null,
    activeNpkPath: '' as string,
    npkTagsMap: {} as Record<string, string[] | null | undefined>,
    swapHistory: [] as SwapHistoryEntry[],
    
    // Swap points state（每个换点记录所属 NPK 文件，支持跨文件互换；路径是稳定定位标识）
    swapPointANpk: '',
    swapPointAPath: '',
    swapPointBNpk: '',
    swapPointBPath: '',
  }),

  getters: {
    selectedAlbum(): AlbumInfo | null {
      if (this.selectedAlbumIndex >= 0 && this.selectedAlbumIndex < this.albums.length) {
        return this.albums[this.selectedAlbumIndex];
      }
      return null;
    },
    selectedSprite(): SpriteInfo | null {
      if (this.selectedSpriteIndex >= 0 && this.selectedSpriteIndex < this.sprites.length) {
        return this.sprites[this.selectedSpriteIndex];
      }
      return null;
    },
    isSwapReady(): boolean {
      const aSet = this.swapPointANpk !== '' && this.swapPointAPath !== '';
      const bSet = this.swapPointBNpk !== '' && this.swapPointBPath !== '';
      if (!aSet || !bSet) return false;
      // 同一文件同一路径即同一个换点，不允许
      if (this.swapPointANpk === this.swapPointBNpk && this.swapPointAPath === this.swapPointBPath) return false;
      return true;
    }
  },

  actions: {
    async loadNpkTagsMap() {
      try {
        const res = await GetNpkTagsMap();
        this.npkTagsMap = res || {};
      } catch (err) {
        console.error('Failed to load custom NPK tags:', err);
      }
    },

    async loadSwapHistory() {
      try {
        const res = await GetSwapHistory();
        this.swapHistory = res || [];
      } catch (err) {
        console.error('Failed to load swap history:', err);
      }
    },

    async deleteHistoryEntry(id: string) {
      try {
        await DeleteSwapHistoryEntry(id);
        this.swapHistory = this.swapHistory.filter(e => e.id !== id);
      } catch (err: any) {
        this.error = err.message || String(err);
      }
    },

    async clearHistory() {
      try {
        await ClearSwapHistory();
        this.swapHistory = [];
      } catch (err: any) {
        this.error = err.message || String(err);
      }
    },

    async setNpkTags(filename: string, tags: string[]) {
      try {
        await SetNpkTags(filename, tags);
        this.npkTagsMap[filename] = tags;
      } catch (err: any) {
        this.error = err.message || String(err);
      }
    },

    async loadLastDirectory() {
      this.loading = true;
      this.error = null;
      try {
        await this.loadNpkTagsMap();
        await this.loadSwapHistory();
        const lastDir = await GetLastDirectory();
        if (lastDir) {
          const files = await ScanNpkDirectory(lastDir);
          this.npkFiles = files || [];
          this.selectedNpkFilename = '';
          this.albums = [];
          this.selectedAlbumIndex = -1;
          this.sprites = [];
          this.selectedSpriteIndex = -1;
          this.activeNpkPath = '';
          this.clearSwapPoints();
        }
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    async selectNpkDirectory() {
      this.loading = true;
      this.error = null;
      try {
        await this.loadNpkTagsMap();
        await this.loadSwapHistory();
        const files = await SelectNpkDirectory();
        this.npkFiles = files || [];
        this.selectedNpkFilename = '';
        this.albums = [];
        this.selectedAlbumIndex = -1;
        this.sprites = [];
        this.selectedSpriteIndex = -1;
        this.activeNpkPath = '';
        this.clearSwapPoints();
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    async selectNpkFile(filename: string) {
      this.selectedNpkFilename = filename;
      this.albums = [];
      this.selectedAlbumIndex = -1;
      this.sprites = [];
      this.selectedSpriteIndex = -1;
      this.loading = true;
      this.error = null;
      try {
        const res = await OpenNpkByBasename(filename);
        this.albums = res || [];
        this.activeNpkPath = filename;
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    async openNpkFile(path: string) {
      this.loading = true;
      this.error = null;
      try {
        const res = await OpenNpk(path);
        this.albums = res || [];
        this.selectedAlbumIndex = -1;
        this.sprites = [];
        this.selectedSpriteIndex = -1;
        this.activeNpkPath = path;
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    async selectAlbum(index: number) {
      this.selectedAlbumIndex = index;
      this.selectedSpriteIndex = -1;
      this.sprites = [];
      this.loading = true;
      this.error = null;
      try {
        const res = await GetSprites(index);
        this.sprites = res || [];
        if (this.sprites.length > 0) {
          this.selectedSpriteIndex = 0;
        }
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    selectSprite(index: number) {
      this.selectedSpriteIndex = index;
    },

    setSwapPointA(path: string) {
      this.swapPointANpk = this.selectedNpkFilename;
      this.swapPointAPath = path;
    },

    setSwapPointB(path: string) {
      this.swapPointBNpk = this.selectedNpkFilename;
      this.swapPointBPath = path;
    },

    clearSwapPoints() {
      this.swapPointANpk = '';
      this.swapPointAPath = '';
      this.swapPointBNpk = '';
      this.swapPointBPath = '';
    },

    async swapPoints() {
      if (!this.isSwapReady) return;
      this.loading = true;
      this.error = null;
      const npkA = this.swapPointANpk;
      const pathA = this.swapPointAPath;
      const npkB = this.swapPointBNpk;
      const pathB = this.swapPointBPath;
      try {
        await SwapAlbumPaths(npkA, pathA, npkB, pathB);

        // Record history entry（记录 A/B 两个文件；同文件时两者相同）
        const entry: SwapHistoryEntry = {
          id: `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
          timestamp: new Date().toISOString(),
          npkFile: npkA,
          npkFileA: npkA,
          npkFileB: npkB,
          pathA,
          pathB,
        };
        await AddSwapHistoryEntry(entry);
        this.swapHistory.unshift(entry);

        // 后端已落盘两个文件；若当前正在查看受影响的文件，重新读取以刷新列表
        await this.refreshIfAffected(npkA, npkB);
        this.clearSwapPoints();
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    // 若当前打开的文件是互换涉及的 A 或 B 文件，重新加载其分包列表并刷新帧预览
    async refreshIfAffected(npkA: string, npkB: string) {
      if (this.selectedNpkFilename !== npkA && this.selectedNpkFilename !== npkB) return;
      const res = await OpenNpkByBasename(this.selectedNpkFilename);
      this.albums = res || [];
      if (this.selectedAlbumIndex !== -1) {
        const spritesRes = await GetSprites(this.selectedAlbumIndex);
        this.sprites = spritesRes || [];
      }
    },

    // Re-apply a historical swap (works as both redo and undo since A↔B is symmetric)
    async swapByHistory(entry: SwapHistoryEntry) {
      this.loading = true;
      this.error = null;
      try {
        const npkA = entry.npkFileA || entry.npkFile || '';
        const npkB = entry.npkFileB || entry.npkFile || '';
        const missing = [...new Set([npkA, npkB])].filter(f => f && !this.npkFiles.includes(f));
        if (!npkA || !npkB) {
          this.error = '历史记录缺少 NPK 文件信息，无法重放';
          return;
        }
        if (missing.length > 0) {
          this.error = `当前目录中找不到历史记录所需的 NPK 文件：${missing.join('、')}`;
          return;
        }

        await SwapAlbumPaths(npkA, entry.pathA, npkB, entry.pathB);

        // Record the re-swap as a new history entry
        const newEntry: SwapHistoryEntry = {
          id: `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
          timestamp: new Date().toISOString(),
          npkFile: npkA,
          npkFileA: npkA,
          npkFileB: npkB,
          pathA: entry.pathA,
          pathB: entry.pathB,
        };
        await AddSwapHistoryEntry(newEntry);
        this.swapHistory.unshift(newEntry);

        // 若当前查看的文件受影响则刷新；否则打开 A 文件以便看到结果
        if (this.selectedNpkFilename === npkA || this.selectedNpkFilename === npkB) {
          await this.refreshIfAffected(npkA, npkB);
        } else {
          await this.selectNpkFile(npkA);
        }
        this.clearSwapPoints();
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    async updateCoords(x: number, y: number) {
      if (this.selectedAlbumIndex === -1 || this.selectedSpriteIndex === -1) return;
      try {
        await UpdateSpriteCoords(this.selectedAlbumIndex, this.selectedSpriteIndex, x, y);
        this.sprites[this.selectedSpriteIndex].x = x;
        this.sprites[this.selectedSpriteIndex].y = y;
      } catch (err: any) {
        this.error = err.message || String(err);
      }
    },

    async updateFrameSize(width: number, height: number) {
      if (this.selectedAlbumIndex === -1 || this.selectedSpriteIndex === -1) return;
      try {
        await UpdateSpriteFrameSize(this.selectedAlbumIndex, this.selectedSpriteIndex, width, height);
        this.sprites[this.selectedSpriteIndex].frameWidth = width;
        this.sprites[this.selectedSpriteIndex].frameHeight = height;
      } catch (err: any) {
        this.error = err.message || String(err);
      }
    },

    async replaceSprite(pngBase64: string, colorBits: string) {
      if (this.selectedAlbumIndex === -1 || this.selectedSpriteIndex === -1) return;
      this.loading = true;
      try {
        await ReplaceSprite(this.selectedAlbumIndex, this.selectedSpriteIndex, pngBase64, colorBits);
        const res = await GetSprites(this.selectedAlbumIndex);
        this.sprites = res || [];
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    async addSprite(pngBase64: string, colorBits: string) {
      if (this.selectedAlbumIndex === -1) return;
      this.loading = true;
      try {
        await AddSprite(this.selectedAlbumIndex, pngBase64, colorBits);
        const res = await GetSprites(this.selectedAlbumIndex);
        this.sprites = res || [];
        this.selectedSpriteIndex = this.sprites.length - 1;
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    async deleteSprite() {
      if (this.selectedAlbumIndex === -1 || this.selectedSpriteIndex === -1) return;
      this.loading = true;
      try {
        await DeleteSprite(this.selectedAlbumIndex, this.selectedSpriteIndex);
        const res = await GetSprites(this.selectedAlbumIndex);
        this.sprites = res || [];
        this.selectedSpriteIndex = this.sprites.length > 0 ? 0 : -1;
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    async saveActiveNpk() {
      this.loading = true;
      try {
        await SaveActiveNpk();
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    async saveActiveNpkAs() {
      this.loading = true;
      try {
        await SaveActiveNpkAs();
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    async exportSprite() {
      if (this.selectedAlbumIndex === -1 || this.selectedSpriteIndex === -1) return;
      try {
        await ExportSpriteToPNG(this.selectedAlbumIndex, this.selectedSpriteIndex);
      } catch (err: any) {
        this.error = err.message || String(err);
      }
    }
  }
});
