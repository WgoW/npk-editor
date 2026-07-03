import { defineStore } from 'pinia';
import { OpenNpk, SelectAndOpenNpk, GetSprites, SaveActiveNpk, ExportSpriteToPNG, ReplaceSprite, AddSprite, DeleteSprite, UpdateSpriteCoords, UpdateSpriteFrameSize } from '../../bindings/npk-editor/npkservice';

export interface AlbumInfo {
  index: number;
  path: string;
  size: number;
  version: string;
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

export const useNpkStore = defineStore('npk', {
  state: () => ({
    albums: [] as AlbumInfo[],
    selectedAlbumIndex: -1,
    sprites: [] as SpriteInfo[],
    selectedSpriteIndex: -1,
    loading: false,
    error: null as string | null,
    activeNpkPath: '' as string,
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
    }
  },

  actions: {
    async selectAndOpenNpk() {
      this.loading = true;
      this.error = null;
      try {
        const res = await SelectAndOpenNpk();
        this.albums = res || [];
        this.selectedAlbumIndex = -1;
        this.sprites = [];
        this.selectedSpriteIndex = -1;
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
        // Refresh sprites list to get new dimensions and preview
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
