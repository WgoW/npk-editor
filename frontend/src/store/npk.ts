import { defineStore } from 'pinia';
import { OpenNpk, GetSprites, SaveActiveNpk, SaveActiveNpkAs, ExportSpriteToPNG, ReplaceSprite, AddSprite, DeleteSprite, UpdateSpriteCoords, UpdateSpriteFrameSize, SelectNpkDirectory, OpenNpkByBasename, SwapAlbums, GetLastDirectory, ScanNpkDirectory, GetNpkTagsMap, SetNpkTags, GetSwapHistory, AddSwapHistoryEntry, DeleteSwapHistoryEntry, ClearSwapHistory } from '../../bindings/npk-editor/npkservice';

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
  npkFile: string;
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
    
    // Swap points state
    swapPointAIndex: -1,
    swapPointAPath: '',
    swapPointBIndex: -1,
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
      return this.swapPointAIndex !== -1 && 
             this.swapPointBIndex !== -1 && 
             this.swapPointAIndex !== this.swapPointBIndex;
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
      this.clearSwapPoints();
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
        this.clearSwapPoints();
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

    setSwapPointA(index: number, path: string) {
      this.swapPointAIndex = index;
      this.swapPointAPath = path;
    },

    setSwapPointB(index: number, path: string) {
      this.swapPointBIndex = index;
      this.swapPointBPath = path;
    },

    clearSwapPoints() {
      this.swapPointAIndex = -1;
      this.swapPointAPath = '';
      this.swapPointBIndex = -1;
      this.swapPointBPath = '';
    },

    async swapPoints() {
      if (!this.isSwapReady) return;
      this.loading = true;
      this.error = null;
      const pathA = this.swapPointAPath;
      const pathB = this.swapPointBPath;
      const idxA = this.swapPointAIndex;
      const idxB = this.swapPointBIndex;
      try {
        await SwapAlbums(idxA, idxB);
        
        // Record history entry
        const entry = {
          id: `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
          timestamp: new Date().toISOString(),
          npkFile: this.selectedNpkFilename,
          pathA,
          pathB,
        };
        await AddSwapHistoryEntry(entry);
        this.swapHistory.unshift(entry);
        
        // Re-read current NPK files layout to refresh the store
        if (this.selectedNpkFilename) {
          const res = await OpenNpkByBasename(this.selectedNpkFilename);
          this.albums = res || [];
          
          // Re-select active album to refresh sprites
          if (this.selectedAlbumIndex !== -1) {
            const spritesRes = await GetSprites(this.selectedAlbumIndex);
            this.sprites = spritesRes || [];
          }
        }
        this.clearSwapPoints();
      } catch (err: any) {
        this.error = err.message || String(err);
      } finally {
        this.loading = false;
      }
    },

    // Re-apply a historical swap (works as both redo and undo since A↔B is symmetric)
    async swapByHistory(entry: SwapHistoryEntry) {
      this.loading = true;
      this.error = null;
      try {
        // Ensure the right NPK is open
        if (this.selectedNpkFilename !== entry.npkFile) {
          const res = await OpenNpkByBasename(entry.npkFile);
          this.albums = res || [];
          this.selectedNpkFilename = entry.npkFile;
          this.activeNpkPath = entry.npkFile;
          this.selectedAlbumIndex = -1;
          this.sprites = [];
          this.selectedSpriteIndex = -1;
        }

        // Find album indices by path
        const idxA = this.albums.findIndex(a => a.path === entry.pathA);
        const idxB = this.albums.findIndex(a => a.path === entry.pathB);
        if (idxA === -1 || idxB === -1) {
          this.error = `未能在 ${entry.npkFile} 中找到对应的分包路径，可能已被修改`;
          return;
        }

        await SwapAlbums(idxA, idxB);

        // Record the re-swap as a new history entry
        const newEntry = {
          id: `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
          timestamp: new Date().toISOString(),
          npkFile: entry.npkFile,
          pathA: entry.pathA,
          pathB: entry.pathB,
        };
        await AddSwapHistoryEntry(newEntry);
        this.swapHistory.unshift(newEntry);

        // Refresh albums and sprites
        const refreshed = await OpenNpkByBasename(entry.npkFile);
        this.albums = refreshed || [];
        if (this.selectedAlbumIndex !== -1) {
          const spritesRes = await GetSprites(this.selectedAlbumIndex);
          this.sprites = spritesRes || [];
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
