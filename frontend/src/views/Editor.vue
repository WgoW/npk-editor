<template>
  <div class="h-screen w-screen flex bg-brand-bg text-brand-text overflow-hidden font-sans select-none">
    <!-- Left Sidebar: Album list -->
    <div class="w-85 bg-brand-sidebar border-r border-brand-border flex flex-col h-full shrink-0">
      <!-- Title Block -->
      <div class="p-5 border-b border-brand-border flex items-center gap-3">
        <div class="w-8 h-8 rounded-lg bg-brand-primary flex-center shadow-md shadow-brand-primary/20">
          <span class="text-xs font-bold tracking-widest text-white">NPK</span>
        </div>
        <div>
          <h1 class="text-sm font-bold tracking-wide text-brand-text">DNF NPK Editor</h1>
          <p class="text-[10px] text-brand-textMuted font-mono uppercase tracking-wider">Webview Workspace</p>
        </div>
      </div>

      <!-- Action Area -->
      <div class="p-5 border-b border-brand-border flex flex-col gap-2.5">
        <button @click="store.selectAndOpenNpk" class="btn-primary w-full justify-center text-xs py-2.5 font-semibold">
          <i class="i-lucide-folder-open text-sm"></i>
          Open NPK File
        </button>

        <button 
          @click="store.saveActiveNpk" 
          :disabled="!store.albums.length"
          class="btn-secondary w-full justify-center text-xs py-2.5 font-semibold disabled:opacity-40 disabled:hover:bg-white disabled:cursor-not-allowed"
        >
          <i class="i-lucide-save text-sm"></i>
          Save NPK File
        </button>

        <div v-if="store.activeNpkPath" class="text-[10px] truncate bg-white/80 px-2.5 py-2 rounded-lg border border-brand-border text-brand-textMuted font-mono shadow-sm" :title="store.activeNpkPath">
          <span class="font-bold text-brand-text">File:</span> {{ getFilename(store.activeNpkPath) }}
        </div>
      </div>

      <!-- Search Bar -->
      <div class="px-5 py-3.5 border-b border-brand-border bg-brand-sidebar/50">
        <div class="relative flex items-center">
          <span class="absolute left-3 text-brand-textMuted">
            <i class="i-lucide-search text-xs"></i>
          </span>
          <input 
            type="text" 
            v-model="searchQuery" 
            placeholder="Search albums..." 
            class="input-field w-full pl-8.5 pr-8 py-2 text-xs rounded-lg shadow-sm border border-brand-border"
          />
          <button v-if="searchQuery" @click="searchQuery = ''" class="absolute right-3 text-brand-textMuted hover:text-brand-text flex-center">
            <i class="i-lucide-x text-xs"></i>
          </button>
        </div>
      </div>

      <!-- Album List -->
      <div class="flex-1 overflow-y-auto custom-scrollbar">
        <div v-if="filteredAlbums.length === 0" class="p-10 text-center text-brand-textMuted text-xs">
          {{ store.albums.length ? 'No matching albums' : 'Open an NPK file to begin' }}
        </div>
        <div 
          v-for="album in filteredAlbums" 
          :key="album.index"
          @click="store.selectAlbum(album.index)"
          :class="[
            'px-5 py-3.5 border-b border-brand-border/50 cursor-pointer transition-all duration-150 flex items-center gap-3',
            store.selectedAlbumIndex === album.index 
              ? 'bg-brand-primary/5 border-l-4 border-l-brand-primary text-brand-primary' 
              : 'hover:bg-brand-card/60'
          ]"
        >
          <span :class="[
            'text-base shrink-0',
            store.selectedAlbumIndex === album.index ? 'text-brand-primary' : 'text-brand-textMuted'
          ]">
            <i class="i-lucide-file-image" v-if="album.version !== 'Other'"></i>
            <i class="i-lucide-music" v-else></i>
          </span>

          <div class="flex-1 min-w-0">
            <div class="text-xs font-semibold truncate text-brand-text" :title="album.path">
              {{ getFilename(album.path) }}
            </div>
            <div class="text-[9px] text-brand-textMuted truncate mt-0.5" :title="album.path">
              {{ getDir(album.path) }}
            </div>
          </div>

          <div class="flex flex-col items-end gap-1 shrink-0">
            <span class="text-[8px] bg-brand-border px-1.5 py-0.5 rounded font-mono text-brand-text font-semibold">
              {{ album.version }}
            </span>
            <span class="text-[8px] text-brand-textMuted font-mono">
              {{ formatSize(album.size) }}
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Center Panel: Sprite Grid -->
    <div class="flex-1 flex flex-col h-full bg-brand-bg overflow-hidden">
      <!-- Top info bar -->
      <div class="px-6 py-4.5 border-b border-brand-border bg-brand-card flex items-center justify-between shadow-sm z-1">
        <div v-if="store.selectedAlbum">
          <h2 class="text-xs font-bold text-brand-text truncate max-w-150" :title="store.selectedAlbum.path">
            {{ getFilename(store.selectedAlbum.path) }}
          </h2>
          <p class="text-[10px] text-brand-textMuted mt-0.5 font-mono">
            Path: {{ store.selectedAlbum.path }} | Version: <span class="text-brand-primary font-bold">{{ store.selectedAlbum.version }}</span>
          </p>
        </div>
        <div v-else class="text-xs font-medium text-brand-textMuted">
          Select an album from the sidebar to view sprites
        </div>

        <!-- Toolbar -->
        <div v-if="store.selectedAlbum" class="flex items-center gap-2">
          <button @click="triggerAddSprite" class="btn-secondary text-[11px] px-3 py-1.5 font-medium">
            <i class="i-lucide-plus text-xs"></i> Add Frame
          </button>
          <button @click="store.deleteSprite" :disabled="store.selectedSpriteIndex === -1" class="btn-secondary text-[11px] px-3 py-1.5 border-red-200 text-red-600 hover:bg-red-50 disabled:opacity-30 disabled:hover:bg-white disabled:cursor-not-allowed">
            <i class="i-lucide-trash text-xs"></i> Delete
          </button>
          <button @click="store.exportSprite" :disabled="store.selectedSpriteIndex === -1" class="btn-secondary text-[11px] px-3 py-1.5">
            <i class="i-lucide-download text-xs"></i> Export
          </button>
        </div>
      </div>

      <!-- Sprite List Grid -->
      <div class="flex-1 overflow-y-auto p-6 custom-scrollbar">
        <div v-if="store.loading" class="h-full flex-center flex-col gap-3">
          <div class="w-7 h-7 border-2 border-brand-primary border-t-transparent rounded-full animate-spin"></div>
          <span class="text-[10px] text-brand-textMuted font-mono">Loading assets...</span>
        </div>
        <div v-else-if="store.error" class="bg-red-50 border border-red-200 p-4.5 rounded-xl flex items-start gap-3">
          <i class="i-lucide-alert-triangle text-red-600 text-base shrink-0 mt-0.5"></i>
          <div>
            <div class="text-xs font-bold text-red-800">Error Occurred</div>
            <div class="text-[10px] text-red-700 mt-1 font-mono break-all">{{ store.error }}</div>
          </div>
        </div>
        <div v-else-if="!store.selectedAlbum" class="h-full flex-center flex-col gap-2.5 text-brand-textMuted opacity-60">
          <i class="i-lucide-image text-3xl"></i>
          <span class="text-xs font-medium">No Album Loaded</span>
        </div>
        <div v-else-if="store.sprites.length === 0" class="h-full flex-center flex-col gap-2 text-brand-textMuted">
          <i class="i-lucide-info text-3xl opacity-40"></i>
          <span class="text-xs">This album contains no sprites. Click 'Add Frame' to import.</span>
        </div>
        <div v-else class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 gap-5">
          <div 
            v-for="sprite in store.sprites" 
            :key="sprite.index"
            @click="store.selectSprite(sprite.index)"
            :class="[
              'card flex flex-col cursor-pointer transition-all duration-200 border border-brand-border',
              store.selectedSpriteIndex === sprite.index 
                ? 'border-brand-primary ring-2 ring-brand-primary/10 shadow-md translate-y--0.5' 
                : 'hover:border-slate-400 hover:shadow-sm'
            ]"
          >
            <!-- Thumbnail area -->
            <div class="h-32 rounded-lg border border-brand-border/60 bg-slate-50 relative flex-center overflow-hidden checkerboard-mini">
              <img 
                v-if="sprite.type !== 'LINK' && sprite.preview" 
                :src="sprite.preview" 
                class="max-w-28 max-h-28 object-contain sprite-pixelated"
                alt="sprite"
              />
              <div v-else-if="sprite.type === 'LINK'" class="flex-center flex-col gap-1 text-brand-accent">
                <i class="i-lucide-link text-lg"></i>
                <span class="text-[9px] font-bold">Link to #{{ sprite.targetIndex }}</span>
              </div>
              <div v-else class="text-brand-textMuted text-xs flex-center flex-col gap-1">
                <i class="i-lucide-eye-off text-base opacity-40"></i>
                <span class="text-[8px]">Empty</span>
              </div>

              <!-- Index tag -->
              <span class="absolute top-2 left-2 px-2 py-0.5 bg-white border border-brand-border text-[9px] font-bold rounded-full font-mono shadow-sm">
                #{{ sprite.index }}
              </span>
            </div>

            <!-- Sprite Metadata Summary -->
            <div class="mt-3.5 flex flex-col gap-1 text-[10px] text-brand-textMuted font-mono">
              <div class="flex justify-between">
                <span>Format:</span>
                <span class="text-brand-text font-bold">{{ sprite.type }}</span>
              </div>
              <div class="flex justify-between" v-if="sprite.type !== 'LINK'">
                <span>Size:</span>
                <span class="text-brand-text">{{ sprite.width }} × {{ sprite.height }}</span>
              </div>
              <div class="flex justify-between" v-if="sprite.type !== 'LINK'">
                <span>Offset:</span>
                <span class="text-brand-text">({{ sprite.x }}, {{ sprite.y }})</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Right Panel: Inspector and Canvas Preview -->
    <div class="w-95 bg-brand-sidebar border-l border-brand-border flex flex-col h-full shrink-0">
      <div class="p-5 border-b border-brand-border">
        <h2 class="text-xs font-bold text-brand-text uppercase tracking-wider">Inspector</h2>
        <p class="text-[9px] text-brand-textMuted mt-0.5 uppercase tracking-wider font-mono">Properties & Actions</p>
      </div>

      <!-- Selected Sprite details -->
      <div v-if="store.selectedSprite" class="flex-1 flex flex-col overflow-y-auto custom-scrollbar">
        <!-- Interactive Preview Area -->
        <div class="p-5 border-b border-brand-border flex flex-col gap-2.5">
          <div class="text-[10px] font-bold uppercase tracking-wider text-brand-textMuted flex justify-between items-center">
            <span>Canvas View</span>
            <div class="flex items-center gap-1.5 text-[10px] bg-white px-2 py-0.5 rounded-lg border border-brand-border font-mono shadow-sm">
              <button @click="zoomOut" class="hover:text-brand-primary" title="Zoom Out"><i class="i-lucide-zoom-out text-[9px]"></i></button>
              <span class="font-bold text-brand-text">{{ Math.round(zoomScale * 100) }}%</span>
              <button @click="zoomIn" class="hover:text-brand-primary" title="Zoom In"><i class="i-lucide-zoom-in text-[9px]"></i></button>
              <button @click="resetZoom" class="hover:text-brand-primary ml-1" title="Reset"><i class="i-lucide-refresh-cw text-[8px]"></i></button>
            </div>
          </div>

          <div class="h-64 border border-brand-border rounded-xl bg-slate-50 relative overflow-hidden flex-center checkerboard shadow-inner">
            <div 
              class="relative flex-center"
              :style="{ transform: `scale(${zoomScale})` }"
            >
              <img 
                v-if="store.selectedSprite.preview" 
                :src="store.selectedSprite.preview" 
                class="sprite-pixelated max-w-60 max-h-60"
                alt="sprite"
              />
              <div v-else class="text-brand-textMuted text-xs flex-center flex-col gap-1">
                <i class="i-lucide-eye-off text-2xl opacity-40"></i>
                <span class="text-[10px]">No texture data</span>
              </div>

              <!-- Coordinate Crosshair marker (X, Y offset representation) -->
              <div 
                v-if="store.selectedSprite.preview"
                class="absolute pointer-events-none w-4 h-4 border border-brand-primary/60 rounded-full"
              >
                <div class="absolute top-1/2 left-0 right-0 h-0.25 bg-brand-primary/60"></div>
                <div class="absolute left-1/2 top-0 bottom-0 w-0.25 bg-brand-primary/60"></div>
              </div>
            </div>
          </div>
        </div>

        <!-- Coordinates Editor -->
        <div class="p-5 border-b border-brand-border flex flex-col gap-3.5">
          <h3 class="text-[10px] font-bold uppercase tracking-wider text-brand-textMuted">Offset Anchors</h3>
          <div class="grid grid-cols-2 gap-4">
            <div class="flex flex-col gap-1">
              <label class="text-[9px] text-brand-textMuted font-mono uppercase">Offset X</label>
              <div class="flex items-center shadow-sm rounded-lg overflow-hidden">
                <input 
                  type="number" 
                  v-model.number="coordsX" 
                  @change="updateCoords"
                  class="input-field w-full text-xs font-mono rounded-r-none border-r-none"
                />
                <div class="flex flex-col shrink-0 border-y border-r border-brand-border bg-white">
                  <button @click="adjustCoord('x', 1)" class="px-2 py-0.75 hover:bg-slate-50 hover:text-brand-primary text-[8px] border-b border-brand-border"><i class="i-lucide-chevron-up"></i></button>
                  <button @click="adjustCoord('x', -1)" class="px-2 py-0.75 hover:bg-slate-50 hover:text-brand-primary text-[8px]"><i class="i-lucide-chevron-down"></i></button>
                </div>
              </div>
            </div>

            <div class="flex flex-col gap-1">
              <label class="text-[9px] text-brand-textMuted font-mono uppercase">Offset Y</label>
              <div class="flex items-center shadow-sm rounded-lg overflow-hidden">
                <input 
                  type="number" 
                  v-model.number="coordsY" 
                  @change="updateCoords"
                  class="input-field w-full text-xs font-mono rounded-r-none border-r-none"
                />
                <div class="flex flex-col shrink-0 border-y border-r border-brand-border bg-white">
                  <button @click="adjustCoord('y', 1)" class="px-2 py-0.75 hover:bg-slate-50 hover:text-brand-primary text-[8px] border-b border-brand-border"><i class="i-lucide-chevron-up"></i></button>
                  <button @click="adjustCoord('y', -1)" class="px-2 py-0.75 hover:bg-slate-50 hover:text-brand-primary text-[8px]"><i class="i-lucide-chevron-down"></i></button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Frame Dimensions Editor -->
        <div class="p-5 border-b border-brand-border flex flex-col gap-3.5">
          <h3 class="text-[10px] font-bold uppercase tracking-wider text-brand-textMuted">Canvas Size</h3>
          <div class="grid grid-cols-2 gap-4">
            <div class="flex flex-col gap-1">
              <label class="text-[9px] text-brand-textMuted font-mono uppercase">Width</label>
              <input 
                type="number" 
                v-model.number="frameWidth" 
                @change="updateFrameSize"
                class="input-field text-xs font-mono shadow-sm"
              />
            </div>
            <div class="flex flex-col gap-1">
              <label class="text-[9px] text-brand-textMuted font-mono uppercase">Height</label>
              <input 
                type="number" 
                v-model.number="frameHeight" 
                @change="updateFrameSize"
                class="input-field text-xs font-mono shadow-sm"
              />
            </div>
          </div>
        </div>

        <!-- Import / Replace Sprite Image Action -->
        <div class="p-5 flex flex-col gap-3.5">
          <h3 class="text-[10px] font-bold uppercase tracking-wider text-brand-textMuted">Replace Texture</h3>
          
          <div class="flex flex-col gap-1.5">
            <label class="text-[9px] text-brand-textMuted font-mono uppercase">Compression Format</label>
            <select v-model="targetColorBits" class="input-field text-xs bg-white shadow-sm cursor-pointer select-none">
              <option value="ARGB_8888">ARGB_8888 (32-bit High Color)</option>
              <option value="ARGB_1555">ARGB_1555 (16-bit 1-bit Alpha)</option>
              <option value="ARGB_4444">ARGB_4444 (16-bit 4-bit Alpha)</option>
            </select>
          </div>

          <button @click="triggerReplaceSprite" class="btn-primary justify-center text-xs py-2.5 w-full font-semibold">
            <i class="i-lucide-image text-sm"></i>
            Upload PNG / Replace
          </button>
        </div>
      </div>

      <div v-else class="flex-1 flex-center flex-col gap-2 text-brand-textMuted p-6 text-center opacity-65">
        <i class="i-lucide-info text-xl"></i>
        <span class="text-xs">Select a frame to configure coordinates and sizes</span>
      </div>
    </div>

    <!-- Hidden File Inputs -->
    <input type="file" ref="replaceFileInput" accept="image/png" @change="onReplaceFileChange" class="hidden" />
    <input type="file" ref="addFileInput" accept="image/png" @change="onAddFileChange" class="hidden" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { useNpkStore } from '../store/npk';

const store = useNpkStore();
const searchQuery = ref('');

// Coordinates & dimensions reactive variables
const coordsX = ref(0);
const coordsY = ref(0);
const frameWidth = ref(0);
const frameHeight = ref(0);
const targetColorBits = ref('ARGB_8888');

// Zoom state
const zoomScale = ref(1);

// File input refs
const replaceFileInput = ref<HTMLInputElement | null>(null);
const addFileInput = ref<HTMLInputElement | null>(null);

// Watch for selected sprite changes
watch(() => store.selectedSprite, (newSprite) => {
  if (newSprite) {
    coordsX.value = newSprite.x;
    coordsY.value = newSprite.y;
    frameWidth.value = newSprite.frameWidth;
    frameHeight.value = newSprite.frameHeight;
  }
}, { immediate: true });

// Filtered albums computed property
const filteredAlbums = computed(() => {
  if (!searchQuery.value) return store.albums;
  const q = searchQuery.value.toLowerCase();
  return store.albums.filter(alb => 
    alb.path.toLowerCase().includes(q)
  );
});

// String parsing helpers
const getFilename = (path: string) => {
  const parts = path.split('/');
  return parts[parts.length - 1];
};

const getDir = (path: string) => {
  const parts = path.split('/');
  if (parts.length <= 1) return '';
  return parts.slice(0, parts.length - 1).join('/');
};

const formatSize = (bytes: number) => {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
};

// Offset coordination methods
const updateCoords = () => {
  store.updateCoords(coordsX.value, coordsY.value);
};

const adjustCoord = (axis: 'x' | 'y', amount: number) => {
  if (axis === 'x') {
    coordsX.value += amount;
  } else {
    coordsY.value += amount;
  }
  updateCoords();
};

const updateFrameSize = () => {
  store.updateFrameSize(frameWidth.value, frameHeight.value);
};

// Zoom operations
const zoomIn = () => {
  if (zoomScale.value < 8) zoomScale.value += 0.25;
};

const zoomOut = () => {
  if (zoomScale.value > 0.25) zoomScale.value -= 0.25;
};

const resetZoom = () => {
  zoomScale.value = 1;
};

// Replace Sprite flow
const triggerReplaceSprite = () => {
  replaceFileInput.value?.click();
};

const onReplaceFileChange = (e: Event) => {
  const input = e.target as HTMLInputElement;
  if (!input.files || input.files.length === 0) return;
  const file = input.files[0];

  const reader = new FileReader();
  reader.onload = async () => {
    const base64 = reader.result as string;
    await store.replaceSprite(base64, targetColorBits.value);
    input.value = '';
  };
  reader.readAsDataURL(file);
};

// Add Sprite flow
const triggerAddSprite = () => {
  addFileInput.value?.click();
};

const onAddFileChange = (e: Event) => {
  const input = e.target as HTMLInputElement;
  if (!input.files || input.files.length === 0) return;
  const file = input.files[0];

  const reader = new FileReader();
  reader.onload = async () => {
    const base64 = reader.result as string;
    await store.addSprite(base64, targetColorBits.value);
    input.value = '';
  };
  reader.readAsDataURL(file);
};
</script>

<style scoped>
.custom-scrollbar::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}
.custom-scrollbar::-webkit-scrollbar-track {
  background: transparent;
}
.custom-scrollbar::-webkit-scrollbar-thumb {
  background: rgba(148, 163, 184, 0.3); /* slate 400 */
  border-radius: 4px;
}
.custom-scrollbar::-webkit-scrollbar-thumb:hover {
  background: rgba(79, 70, 229, 0.4);   /* brand-primary */
}

.sprite-pixelated {
  image-rendering: pixelated;
  image-rendering: crisp-edges;
}

.checkerboard {
  background-image: linear-gradient(45deg, #f1f5f9 25%, transparent 25%),
                    linear-gradient(-45deg, #f1f5f9 25%, transparent 25%),
                    linear-gradient(45deg, transparent 75%, #f1f5f9 75%),
                    linear-gradient(-45deg, transparent 75%, #f1f5f9 75%);
  background-size: 16px 16px;
  background-position: 0 0, 0 8px, 8px -8px, -8px 0px;
  background-color: #ffffff;
}

.checkerboard-mini {
  background-image: linear-gradient(45deg, #f1f5f9 25%, transparent 25%),
                    linear-gradient(-45deg, #f1f5f9 25%, transparent 25%),
                    linear-gradient(45deg, transparent 75%, #f1f5f9 75%),
                    linear-gradient(-45deg, transparent 75%, #f1f5f9 75%);
  background-size: 10px 10px;
  background-position: 0 0, 0 5px, 5px -5px, -5px 0px;
  background-color: #ffffff;
}
</style>
