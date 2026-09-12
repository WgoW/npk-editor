<template>
  <div class="h-screen w-screen flex bg-brand-bg text-brand-text overflow-hidden font-sans select-none">
    <!-- Sidebar 1: NPK Files list (Far Left) -->
    <div class="w-60 bg-brand-sidebar border-r border-brand-border flex flex-col h-full shrink-0">
      <!-- Title Block -->
      <div class="p-4 border-b border-brand-border flex items-center gap-2.5 bg-white">
        <div class="w-7 h-7 rounded-lg bg-brand-primary flex-center shadow-sm shadow-brand-primary/20 shrink-0">
          <span class="text-[10px] font-bold tracking-wider text-white">DNF</span>
        </div>
        <div class="min-w-0">
          <h1 class="text-xs font-bold truncate text-brand-text">DNF NPK 编辑器</h1>
          <p class="text-[8px] text-brand-textMuted font-mono uppercase tracking-wider">NPK 目录模式</p>
        </div>
      </div>

      <!-- Action Area -->
      <div class="p-4 border-b border-brand-border flex flex-col gap-2.5 bg-white/40">
        <n-button type="primary" secondary block @click="store.selectNpkDirectory" size="medium" class="font-semibold">
          <template #icon>
            <i class="i-lucide-folder-open inline-block w-3.5 h-3.5 align-middle shrink-0"></i>
          </template>
          选择 NPK 目录
        </n-button>

        <div v-if="store.selectedNpkFilename" class="flex flex-col gap-2">
          <n-button type="primary" block @click="handleSave" size="medium" class="font-bold">
            <template #icon>
              <i class="i-lucide-save inline-block w-3.5 h-3.5 align-middle shrink-0"></i>
            </template>
            保存文件
          </n-button>
          <n-button block @click="handleSaveAs" size="medium" class="font-semibold">
            <template #icon>
              <i class="i-lucide-share-2 inline-block w-3.5 h-3.5 align-middle shrink-0"></i>
            </template>
            文件另存为...
          </n-button>
        </div>

        <div v-if="store.selectedNpkFilename" class="text-[9px] truncate bg-white px-2.5 py-2 rounded-lg border border-brand-border text-brand-textMuted font-mono shadow-[0_1px_3px_rgba(0,0,0,0.02)] mt-0.5">
          <span class="font-bold text-brand-text">当前打开:</span>
          <div class="truncate mt-0.5 font-bold text-brand-primary" :title="store.selectedNpkFilename">{{ store.selectedNpkFilename }}</div>
        </div>
      </div>

      <!-- Search Bar -->
      <div class="px-4 py-3 border-b border-brand-border bg-white/20">
        <n-input v-model:value="npkSearchQuery" placeholder="搜索 NPK 文件..." size="small" clearable>
          <template #prefix>
            <i class="i-lucide-search inline-block w-3.5 h-3.5 align-middle text-slate-400"></i>
          </template>
        </n-input>
      </div>

      <!-- NPK Files List -->
      <div class="flex-1 overflow-hidden bg-white/5 relative">
        <div v-if="filteredNpkFiles.length === 0" class="p-6 text-center text-brand-textMuted text-[11px]">
          {{ store.npkFiles.length ? '未找到匹配的 NPK' : '请先选择 NPK 目录' }}
        </div>
        <n-virtual-list
          v-else
          :items="filteredNpkFiles"
          :item-size="82"
          key-field="key"
          class="h-full custom-scrollbar"
        >
          <template #default="{ item }">
            <div 
              @click="store.selectNpkFile(item.name)"
              :class="[
                'px-4 py-3 border-b border-brand-border/40 cursor-pointer transition-all duration-150 flex flex-col gap-1 min-w-0 border-l-3 group h-[82px] justify-center',
                store.selectedNpkFilename === item.name 
                  ? 'bg-brand-primary/5 border-l-brand-primary text-brand-primary shadow-xs' 
                  : 'border-l-transparent hover:bg-brand-card/60'
              ]"
            >
              <div class="flex items-center gap-2 w-full min-w-0">
                <i class="i-lucide-package text-xs shrink-0 inline-block align-middle w-3.5 h-3.5" :class="store.selectedNpkFilename === item.name ? 'text-brand-primary' : 'text-brand-textMuted'"></i>
                <span class="text-[11px] truncate flex-1 font-medium select-text" :class="store.selectedNpkFilename === item.name ? 'font-bold' : ''" :title="item.name">{{ item.name }}</span>
                
                <!-- Copy NPK Name Button (shows on hover) -->
                <div @click.stop class="shrink-0 opacity-0 group-hover:opacity-100 transition-opacity duration-150 mr-0.5">
                  <button @click="copyToClipboard(item.name, 'NPK 文件名')" class="hover:text-brand-primary p-0.5 rounded cursor-pointer flex-center" title="复制 NPK 文件名">
                    <i class="i-lucide-copy inline-block w-3 h-3 align-middle text-slate-400 hover:text-brand-primary"></i>
                  </button>
                </div>

                <!-- Custom tags editor trigger (shows on hover) -->
                <div @click.stop class="shrink-0 opacity-0 group-hover:opacity-100 transition-opacity duration-150">
                  <n-popover trigger="click" placement="right-start" @update:show="(show) => show && startEditingTags(item.name)">
                    <template #trigger>
                      <button class="hover:text-brand-primary p-0.5 rounded cursor-pointer flex-center" title="编辑自定义标签">
                        <i class="i-lucide-tag inline-block w-3 h-3 align-middle text-slate-400 hover:text-brand-primary"></i>
                      </button>
                    </template>
                    <div class="p-3 w-60 flex flex-col gap-2 bg-white rounded-lg select-none animate-fade-in">
                      <div class="text-[10px] font-bold text-slate-500 uppercase tracking-wider">编辑 NPK 自定义标签</div>
                      <n-dynamic-tags v-model:value="editingTags" @update:value="saveCustomTags" />
                      <p class="text-[8px] text-slate-400 mt-0.5">按 Enter 键保存标签，点击小叉删除。</p>
                    </div>
                  </n-popover>
                </div>
              </div>

              <!-- Tags badge row -->
              <div class="flex flex-wrap gap-1 pl-5.5 w-full">
                <!-- Automatic Tags -->
                <span 
                  v-for="tag in getAutoNpkTags(item.name)" 
                  :key="tag" 
                  :class="[
                    'text-[8px] px-1 py-0.25 rounded font-bold font-sans tracking-wide scale-90 origin-left shrink-0',
                    tag === '自制补丁' ? 'bg-amber-50 text-amber-600 border border-amber-200' :
                    tag === '官方资源' ? 'bg-slate-100 text-slate-500 border border-slate-200' :
                    tag === '鬼剑士' ? 'bg-red-50 text-red-600 border border-red-100' :
                    tag === '格斗家' ? 'bg-orange-50 text-orange-600 border border-orange-100' :
                    tag === '神枪手' ? 'bg-sky-50 text-sky-600 border border-sky-100' :
                    tag === '魔法师' ? 'bg-purple-50 text-purple-600 border border-purple-100' :
                    tag === '圣职者' ? 'bg-amber-50 text-amber-600 border border-amber-100' :
                    'bg-slate-100 text-slate-500 border border-slate-200'
                  ]"
                >
                  {{ tag }}
                </span>
                <!-- Custom Tags -->
                <span 
                  v-for="tag in (store.npkTagsMap[item.name] || [])" 
                  :key="tag" 
                  class="text-[8px] px-1 py-0.25 rounded font-bold font-sans tracking-wide scale-90 origin-left shrink-0 bg-brand-primary/10 text-brand-primary border border-brand-primary/20"
                >
                  {{ tag }}
                </span>
              </div>
            </div>
          </template>
        </n-virtual-list>
      </div>
    </div>

    <!-- Sidebar 2: IMG Albums list inside active NPK (Middle Left) -->
    <div class="w-64 bg-slate-50 border-r border-brand-border flex flex-col h-full shrink-0">
      <div class="p-4 border-b border-brand-border bg-white flex items-center justify-between shadow-xs">
        <span class="text-xs font-bold text-brand-text">分包 (IMG) 列表</span>
        <span v-if="store.albums.length" class="text-[10px] bg-slate-200 text-slate-700 px-1.5 py-0.25 rounded font-mono font-bold">
          {{ store.albums.length }}
        </span>
      </div>

      <!-- Swap Points Panel (DNF Skin Replacement Tool) -->
      <div v-if="store.selectedNpkFilename" class="p-3 border-b border-brand-border bg-slate-100 flex flex-col gap-2">
        <div class="text-[9px] font-bold text-slate-500 uppercase tracking-wider flex justify-between items-center">
          <span>外观双向替换工具</span>
          <button 
            v-if="store.swapPointAPath || store.swapPointBPath" 
            @click="store.clearSwapPoints" 
            class="text-[9px] text-red-500 hover:text-red-700 bg-transparent border-none cursor-pointer font-bold"
          >
            清空
          </button>
        </div>
        <div class="text-[8px] text-slate-400 leading-tight">
          换点可跨文件：先设 A，再切到另一个 NPK 设 B，切换文件不会清除已设的换点。
        </div>
        <div class="grid grid-cols-2 gap-2 text-[9px]">
          <div class="bg-white p-2 rounded-lg border border-slate-200 flex flex-col min-w-0 shadow-xs">
            <span class="text-slate-400 font-mono font-bold">替换点 A:</span>
            <span class="truncate font-bold mt-0.5 text-slate-700" :class="store.swapPointAPath ? 'text-brand-primary' : ''" :title="store.swapPointAPath || '未设置'">
              {{ store.swapPointAPath ? getFilename(store.swapPointAPath) : '【未设置】' }}
            </span>
            <span v-if="store.swapPointANpk" class="truncate text-[8px] text-slate-400 font-mono mt-0.5" :title="store.swapPointANpk">
              {{ store.swapPointANpk }}
            </span>
            <n-button 
              size="tiny" 
              type="primary" 
              secondary 
              class="mt-1.5 text-[9px] font-bold" 
              :disabled="!store.selectedAlbum"
              @click="store.selectedAlbum && store.setSwapPointA(store.selectedAlbum.path)"
            >
              设为 A
            </n-button>
          </div>
          <div class="bg-white p-2 rounded-lg border border-slate-200 flex flex-col min-w-0 shadow-xs">
            <span class="text-slate-400 font-mono font-bold">替换点 B:</span>
            <span class="truncate font-bold mt-0.5 text-slate-700" :class="store.swapPointBPath ? 'text-brand-primary' : ''" :title="store.swapPointBPath || '未设置'">
              {{ store.swapPointBPath ? getFilename(store.swapPointBPath) : '【未设置】' }}
            </span>
            <span v-if="store.swapPointBNpk" class="truncate text-[8px] text-slate-400 font-mono mt-0.5" :title="store.swapPointBNpk">
              {{ store.swapPointBNpk }}
            </span>
            <n-button 
              size="tiny" 
              type="primary" 
              secondary 
              class="mt-1.5 text-[9px] font-bold" 
              :disabled="!store.selectedAlbum"
              @click="store.selectedAlbum && store.setSwapPointB(store.selectedAlbum.path)"
            >
              设为 B
            </n-button>
          </div>
        </div>
        <!-- Prominent swap button when both A and B are set -->
        <n-button 
          v-if="store.isSwapReady"
          type="primary" 
          block 
          @click="handleSwap"
          size="small"
          class="font-bold mt-1 shadow-md shadow-brand-primary/20 animate-pulse"
        >
          <template #icon>
            <i class="i-lucide-arrow-left-right inline-block w-3.5 h-3.5 align-middle shrink-0"></i>
          </template>
          {{ store.swapPointANpk === store.swapPointBNpk ? '双向对调外观 (A ↔ B)' : '跨文件对调外观 (A ↔ B)' }}
        </n-button>
      </div>

      <!-- Swap History Panel -->
      <div v-if="store.swapHistory.length > 0" class="border-b border-brand-border bg-white/60">
        <!-- Collapsible header -->
        <button 
          @click="showSwapHistory = !showSwapHistory"
          class="w-full px-3 py-2 flex items-center gap-2 text-[9px] font-bold text-slate-500 uppercase tracking-wider hover:bg-slate-100 transition-colors"
        >
          <i class="i-lucide-history inline-block w-3 h-3 align-middle shrink-0"></i>
          <span class="flex-1 text-left">替换历史 ({{ store.swapHistory.length }})</span>
          <i 
            :class="showSwapHistory ? 'i-lucide-chevron-up' : 'i-lucide-chevron-down'"
            class="inline-block w-3 h-3 align-middle"
          ></i>
          <button 
            v-if="showSwapHistory"
            @click.stop="handleClearHistory"
            class="text-red-400 hover:text-red-600 px-1 py-0.25 rounded text-[8px] font-bold"
            title="清空全部历史"
          >
            全部清空
          </button>
        </button>

        <!-- History entries list -->
        <div v-show="showSwapHistory" class="max-h-48 overflow-y-auto custom-scrollbar">
          <div 
            v-for="entry in store.swapHistory" 
            :key="entry.id"
            class="px-3 py-2 border-b border-slate-100 last:border-0 hover:bg-brand-primary/5 transition-colors group/entry"
          >
            <!-- NPK file badge（跨文件时显示 A ↔ B 两个文件） -->
            <div class="flex items-center justify-between gap-1 mb-1">
              <span class="text-[8px] font-bold bg-slate-100 text-slate-500 px-1.5 py-0.25 rounded font-mono truncate max-w-[75%]" :title="historyFileLabel(entry)">
                {{ historyFileLabel(entry) }}
              </span>
              <span class="text-[8px] text-slate-400 font-mono shrink-0">{{ formatHistoryTime(entry.timestamp) }}</span>
            </div>
            <!-- Path A ↔ B -->
            <div class="text-[9px] text-slate-600 font-semibold truncate" :title="getFilename(entry.pathA)">
              <span class="text-brand-primary font-bold">A</span> {{ getFilename(entry.pathA) }}
            </div>
            <div class="text-[9px] text-slate-600 font-semibold truncate" :title="getFilename(entry.pathB)">
              <span class="text-emerald-600 font-bold">B</span> {{ getFilename(entry.pathB) }}
            </div>
            <!-- Action buttons: re-swap / delete -->
            <div class="flex gap-1.5 mt-1.5 opacity-0 group-hover/entry:opacity-100 transition-opacity">
              <n-button 
                size="tiny" 
                type="primary" 
                secondary
                @click="handleReswap(entry)"
                class="text-[8px] font-bold flex-1"
              >
                <template #icon>
                  <i class="i-lucide-refresh-cw inline-block w-2.5 h-2.5 align-middle"></i>
                </template>
                再次对调
              </n-button>
              <n-button 
                size="tiny" 
                type="error" 
                ghost
                @click="store.deleteHistoryEntry(entry.id)"
                class="text-[8px] font-bold"
              >
                <template #icon>
                  <i class="i-lucide-trash-2 inline-block w-2.5 h-2.5 align-middle"></i>
                </template>
              </n-button>
            </div>
          </div>
        </div>
      </div>

      <!-- Search Bar -->
      <div class="px-4 py-3 border-b border-brand-border bg-white/40">
        <n-input v-model:value="albumSearchQuery" placeholder="搜索分包路径或标签..." size="small" :disabled="!store.albums.length" clearable>
          <template #prefix>
            <i class="i-lucide-search inline-block w-3.5 h-3.5 align-middle text-slate-400"></i>
          </template>
        </n-input>
      </div>

      <!-- Albums List -->
      <div class="flex-1 overflow-hidden bg-slate-50/30 relative">
        <div v-if="!store.selectedNpkFilename" class="p-10 text-center text-brand-textMuted text-[11px] opacity-70">
          请在左侧选择 NPK 文件
        </div>
        <div v-else-if="filteredAlbums.length === 0" class="p-10 text-center text-brand-textMuted text-[11px]">
          无匹配的 IMG 包
        </div>
        <n-virtual-list
          v-else
          :items="filteredAlbums"
          :item-size="78"
          key-field="index"
          class="h-full custom-scrollbar"
        >
          <template #default="{ item: album }">
            <div 
              @click="store.selectAlbum(album.index)"
              :class="[
                'px-4 py-3 border-b border-brand-border/40 cursor-pointer transition-all duration-150 flex flex-col min-w-0 border-l-4 h-[78px] justify-center group',
                store.selectedAlbumIndex === album.index 
                  ? 'bg-brand-primary/8 border-l-brand-primary shadow-xs' 
                  : 'border-l-transparent hover:bg-slate-200/40'
              ]"
            >
              <div class="flex items-center gap-2.5 w-full">
                <span class="text-xs shrink-0 flex items-center justify-center transition-colors" :class="store.selectedAlbumIndex === album.index ? 'text-brand-primary' : 'text-brand-textMuted'">
                  <i class="i-lucide-file-image inline-block w-3.5 h-3.5" v-if="album.version !== 'Other'"></i>
                  <i class="i-lucide-music inline-block w-3.5 h-3.5" v-else></i>
                </span>

                <div class="flex-1 min-w-0">
                  <div class="text-[11px] truncate transition-colors select-text" :class="store.selectedAlbumIndex === album.index ? 'text-brand-primary font-bold' : 'text-brand-text font-semibold'" :title="album.path">
                    {{ getFilename(album.path) }}
                  </div>
                  <div class="text-[9px] truncate mt-0.5 transition-colors select-text" :class="store.selectedAlbumIndex === album.index ? 'text-brand-primary/75' : 'text-brand-textMuted'" :title="album.path">
                    {{ getDir(album.path) }}
                  </div>
                </div>

                <div class="flex flex-col items-end gap-0.5 shrink-0 font-mono text-[8px] relative w-16 h-8 justify-center">
                  <!-- Version/Size (visible by default, hidden on hover) -->
                  <div class="flex flex-col items-end gap-0.5 group-hover:opacity-0 transition-opacity duration-150">
                    <span class="px-1.5 rounded scale-90 origin-right transition-colors" :class="store.selectedAlbumIndex === album.index ? 'bg-brand-primary/20 text-brand-primary font-bold' : 'bg-brand-border text-brand-text'">{{ album.version }}</span>
                    <span class="scale-90 origin-right mt-0.5 transition-colors" :class="store.selectedAlbumIndex === album.index ? 'text-brand-primary/80 font-bold' : 'text-brand-textMuted'">{{ formatSize(album.size) }}</span>
                  </div>
                  <!-- Copy buttons (hidden by default, visible on hover) -->
                  <div @click.stop class="absolute inset-0 flex items-center justify-end gap-1 opacity-0 group-hover:opacity-100 transition-opacity duration-150">
                    <button @click="copyToClipboard(getFilename(album.path), 'IMG 文件名')" class="hover:text-brand-primary p-0.5 bg-white hover:bg-slate-100 rounded border border-slate-200 cursor-pointer flex items-center justify-center" title="复制文件名">
                      <i class="i-lucide-copy inline-block w-3 h-3 text-slate-500 hover:text-brand-primary"></i>
                    </button>
                    <button @click="copyToClipboard(album.path, 'IMG 完整路径')" class="hover:text-brand-primary p-0.5 bg-white hover:bg-slate-100 rounded border border-slate-200 cursor-pointer flex items-center justify-center" title="复制完整路径">
                      <i class="i-lucide-link inline-block w-3 h-3 text-slate-500 hover:text-brand-primary"></i>
                    </button>
                  </div>
                </div>
              </div>

              <!-- Tags badge row -->
              <div v-if="album.tags && album.tags.length > 0" class="flex flex-wrap gap-1 mt-1.5 pl-6">
                <span 
                  v-for="tag in album.tags" 
                  :key="tag" 
                  :class="[
                    'text-[8px] px-1.5 py-0.25 rounded font-bold font-sans tracking-wide scale-90 origin-left shrink-0',
                    tag === '默认初始' ? 'bg-emerald-100 text-emerald-700 border border-emerald-200' : 
                    tag.includes('鬼剑士') ? 'bg-red-50 text-red-700 border border-red-100' :
                    tag.includes('格斗家') ? 'bg-orange-50 text-orange-700 border border-orange-100' :
                    tag.includes('神枪手') ? 'bg-sky-50 text-sky-700 border border-sky-100' :
                    tag.includes('魔法师') ? 'bg-purple-50 text-purple-700 border border-purple-100' :
                    tag.includes('圣职者') ? 'bg-amber-50 text-amber-700 border border-amber-100' :
                    'bg-slate-100 text-slate-700 border border-slate-200'
                  ]"
                >
                  {{ tag }}
                </span>
              </div>
            </div>
          </template>
        </n-virtual-list>
      </div>
    </div>

    <!-- Center Panel: Sprite Grid -->
    <div class="flex-1 flex flex-col h-full bg-brand-bg overflow-hidden relative">
      <!-- Top info bar -->
      <div class="px-6 py-4 border-b border-brand-border bg-brand-card flex items-center justify-between shadow-sm z-1">
        <div v-if="store.selectedAlbum" class="min-w-0 flex-1 mr-4">
          <h2 class="text-xs font-bold text-brand-text truncate max-w-60" :title="store.selectedAlbum.path">
            {{ getFilename(store.selectedAlbum.path) }}
          </h2>
          <p class="text-[9px] text-brand-textMuted mt-0.5 font-mono truncate">
            内部路径: {{ store.selectedAlbum.path }} | 格式版本: <span class="text-brand-primary font-bold">{{ store.selectedAlbum.version }}</span>
          </p>
        </div>
        <div v-else class="text-xs font-medium text-brand-textMuted flex-1">
          选择左侧分包以查看帧贴图
        </div>

        <!-- Toolbar -->
        <div v-if="store.selectedAlbum" class="flex items-center gap-2 shrink-0">
          <n-button size="small" @click="triggerAddSprite" class="font-semibold">
            <template #icon>
              <i class="i-lucide-plus inline-block w-3.5 h-3.5 align-middle"></i>
            </template>
            添加帧
          </n-button>
          <n-button size="small" type="error" secondary :disabled="store.selectedSpriteIndex === -1" @click="handleDeleteSprite" class="font-semibold">
            <template #icon>
              <i class="i-lucide-trash inline-block w-3.5 h-3.5 align-middle"></i>
            </template>
            删除帧
          </n-button>
          <n-button size="small" :disabled="store.selectedSpriteIndex === -1" @click="handleExport" class="font-semibold">
            <template #icon>
              <i class="i-lucide-download inline-block w-3.5 h-3.5 align-middle"></i>
            </template>
            导出帧
          </n-button>
        </div>
      </div>

      <!-- Sprite List Grid -->
      <div class="flex-1 overflow-y-auto p-6 custom-scrollbar">
        <div v-if="store.loading" class="h-full flex-center flex-col gap-3">
          <n-spin size="medium" />
          <span class="text-[10px] text-brand-textMuted font-mono">正在加载数据...</span>
        </div>
        <!-- 错误条：常驻直到下一次操作重置或被手动关闭，正文可选中/复制 -->
        <div v-else-if="store.error" class="bg-red-50 border border-red-200 p-4.5 rounded-xl flex items-start gap-3">
          <i class="i-lucide-alert-triangle text-red-600 text-base shrink-0 mt-0.5"></i>
          <div class="flex-1 min-w-0">
            <div class="flex items-center justify-between gap-2">
              <div class="text-xs font-bold text-red-800">发生错误</div>
              <div class="flex gap-1 shrink-0">
                <n-button size="tiny" type="error" secondary class="text-[8px] font-bold" @click="copyErrorText">
                  <template #icon>
                    <i class="i-lucide-copy inline-block w-2.5 h-2.5 align-middle"></i>
                  </template>
                  复制
                </n-button>
                <n-button size="tiny" type="error" ghost class="text-[8px] font-bold" @click="store.clearError" title="关闭错误提示">
                  <template #icon>
                    <i class="i-lucide-x inline-block w-2.5 h-2.5 align-middle"></i>
                  </template>
                </n-button>
              </div>
            </div>
            <div class="text-[10px] text-red-700 mt-1 font-mono break-all select-text">{{ store.error }}</div>
          </div>
        </div>
        <div v-else-if="!store.selectedAlbum" class="h-full flex-center flex-col gap-2.5 text-brand-textMuted opacity-60">
          <i class="i-lucide-image text-2xl"></i>
          <span class="text-xs">请在左侧选择具体的 IMG 包</span>
        </div>
        <div v-else-if="store.sprites.length === 0" class="h-full flex-center flex-col gap-2 text-brand-textMuted">
          <i class="i-lucide-info text-2xl opacity-40"></i>
          <span class="text-xs">该 IMG 包不包含任何帧。点击“添加帧”导入图片。</span>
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
                <i class="i-lucide-link text-base inline-block w-4 h-4 align-middle"></i>
                <span class="text-[9px] font-bold">引用帧 #{{ sprite.targetIndex }}</span>
              </div>
              <div v-else class="text-brand-textMuted text-[11px] flex-center flex-col gap-1">
                <i class="i-lucide-eye-off text-sm opacity-40 inline-block w-3.5 h-3.5 align-middle"></i>
                <span class="text-[8px]">空白帧</span>
              </div>

              <!-- Index tag -->
              <span class="absolute top-2 left-2 px-2 py-0.5 bg-white border border-brand-border text-[9px] font-bold rounded-full font-mono shadow-sm">
                #{{ sprite.index }}
              </span>
            </div>

            <!-- Sprite Metadata Summary -->
            <div class="mt-3 flex flex-col gap-0.5 text-[9px] text-brand-textMuted font-mono">
              <div class="flex justify-between">
                <span>格式:</span>
                <span class="text-brand-text font-bold">{{ sprite.type }}</span>
              </div>
              <div class="flex justify-between" v-if="sprite.type !== 'LINK'">
                <span>尺寸:</span>
                <span class="text-brand-text">{{ sprite.width }} × {{ sprite.height }}</span>
              </div>
              <div class="flex justify-between" v-if="sprite.type !== 'LINK'">
                <span>偏移:</span>
                <span class="text-brand-text">({{ sprite.x }}, {{ sprite.y }})</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Right Panel: Inspector and Canvas Preview (Far Right) -->
    <div class="w-80 bg-brand-sidebar border-l border-brand-border flex flex-col h-full shrink-0">
      <div class="p-4 border-b border-brand-border bg-white shadow-xs">
        <h2 class="text-xs font-bold text-brand-text">属性检查器</h2>
        <p class="text-[9px] text-brand-textMuted mt-0.5 font-mono uppercase tracking-wider">Frame Inspector</p>
      </div>

      <!-- Selected Sprite details -->
      <div v-if="store.selectedSprite" class="flex-1 flex flex-col overflow-y-auto custom-scrollbar bg-slate-50/20">
        <!-- Interactive Preview Area -->
        <div class="p-4 border-b border-brand-border flex flex-col gap-2 bg-white/40">
          <div class="text-[10px] font-bold uppercase tracking-wider text-brand-textMuted flex justify-between items-center select-none">
            <span class="flex items-center gap-1">画布预览</span>
            <div class="flex items-center gap-2">
              <n-checkbox v-model:checked="isPlayAnimation" size="small" class="text-[9px]">
                <span class="text-[9px] font-semibold text-brand-text font-sans">播放动画</span>
              </n-checkbox>
              <div class="flex items-center gap-1.5 text-[9px] bg-white px-2 py-0.5 rounded-md border border-brand-border font-mono shadow-xs">
                <button @click="zoomOut" class="hover:text-brand-primary cursor-pointer" title="缩小"><i class="i-lucide-zoom-out text-[9px] inline-block align-middle w-2.5 h-2.5"></i></button>
                <span class="font-bold text-brand-text">{{ Math.round(zoomScale * 100) }}%</span>
                <button @click="zoomIn" class="hover:text-brand-primary cursor-pointer" title="放大"><i class="i-lucide-zoom-in text-[9px] inline-block align-middle w-2.5 h-2.5"></i></button>
                <button @click="resetZoom" class="hover:text-brand-primary cursor-pointer ml-1" title="重置"><i class="i-lucide-refresh-cw text-[8px] inline-block align-middle w-2 h-2"></i></button>
              </div>
            </div>
          </div>

          <div class="h-56 border border-brand-border rounded-xl bg-slate-50 relative overflow-hidden flex-center checkerboard shadow-inner">
            <div 
              class="relative flex-center"
              :style="{ transform: `scale(${zoomScale})` }"
            >
              <img 
                v-if="store.selectedSprite.preview" 
                :src="store.selectedSprite.preview" 
                class="sprite-pixelated max-w-48 max-h-48"
                alt="sprite"
              />
              <div v-else class="text-brand-textMuted text-xs flex-center flex-col gap-1">
                <i class="i-lucide-eye-off text-xl opacity-40 inline-block w-4 h-4 align-middle"></i>
                <span class="text-[9px]">无纹理数据</span>
              </div>

              <!-- Coordinate Crosshair marker (X, Y offset representation) -->
              <div 
                v-if="store.selectedSprite.preview"
                class="absolute pointer-events-none w-3 h-3 border border-brand-primary/60 rounded-full"
              >
                <div class="absolute top-1/2 left-0 right-0 h-0.25 bg-brand-primary/60"></div>
                <div class="absolute left-1/2 top-0 bottom-0 w-0.25 bg-brand-primary/60"></div>
              </div>
            </div>
          </div>
        </div>

        <!-- Coordinates Editor -->
        <div class="p-4 border-b border-brand-border flex flex-col gap-3 bg-white/40">
          <h3 class="text-[10px] font-bold uppercase tracking-wider text-brand-textMuted">贴图偏移</h3>
          <div class="grid grid-cols-2 gap-3.5">
            <div class="flex flex-col gap-1.5">
              <label class="text-[9px] text-brand-textMuted font-mono">偏移 X</label>
              <n-input-number 
                v-model:value="coordsX" 
                @update:value="updateCoords"
                size="small" 
                button-placement="both"
                class="w-full font-mono bg-white"
              />
            </div>

            <div class="flex flex-col gap-1.5">
              <label class="text-[9px] text-brand-textMuted font-mono">偏移 Y</label>
              <n-input-number 
                v-model:value="coordsY" 
                @update:value="updateCoords"
                size="small" 
                button-placement="both"
                class="w-full font-mono bg-white"
              />
            </div>
          </div>
        </div>

        <!-- Frame Dimensions Editor -->
        <div class="p-4 border-b border-brand-border flex flex-col gap-3 bg-white/40">
          <h3 class="text-[10px] font-bold uppercase tracking-wider text-brand-textMuted">画布大小</h3>
          <div class="grid grid-cols-2 gap-3.5">
            <div class="flex flex-col gap-1.5">
              <label class="text-[9px] text-brand-textMuted font-mono">宽度</label>
              <n-input-number 
                v-model:value="frameWidth" 
                @update:value="updateFrameSize"
                size="small" 
                class="w-full font-mono bg-white"
              />
            </div>
            <div class="flex flex-col gap-1.5">
              <label class="text-[9px] text-brand-textMuted font-mono">高度</label>
              <n-input-number 
                v-model:value="frameHeight" 
                @update:value="updateFrameSize"
                size="small" 
                class="w-full font-mono bg-white"
              />
            </div>
          </div>
        </div>

        <!-- Import / Replace Sprite Image Action -->
        <div class="p-4 flex flex-col gap-3.5 bg-white/40">
          <h3 class="text-[10px] font-bold uppercase tracking-wider text-brand-textMuted">替换贴图纹理</h3>
          
          <div class="flex flex-col gap-1.5">
            <label class="text-[9px] text-brand-textMuted font-mono">压缩色彩格式</label>
            <n-select 
              v-model:value="targetColorBits" 
              :options="colorBitOptions" 
              size="small" 
              class="bg-white"
            />
          </div>

          <n-button type="primary" block @click="triggerReplaceSprite" size="medium" class="font-semibold mt-1">
            <template #icon>
              <i class="i-lucide-image inline-block w-4 h-4 align-middle"></i>
            </template>
            上传 PNG / 替换贴图
          </n-button>
        </div>
      </div>

      <div v-else class="flex-1 flex-center flex-col gap-2 text-brand-textMuted p-6 text-center opacity-65 bg-slate-50/20">
        <i class="i-lucide-info text-lg inline-block w-5 h-5 align-middle"></i>
        <span class="text-xs">选择帧后可编辑坐标与尺寸</span>
      </div>
    </div>

    <!-- Hidden File Inputs -->
    <input type="file" ref="replaceFileInput" accept="image/png" @change="onReplaceFileChange" class="hidden" />
    <input type="file" ref="addFileInput" accept="image/png" @change="onAddFileChange" class="hidden" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue';
import { useNpkStore, type SwapHistoryEntry } from '../store/npk';
import { 
  NButton, 
  NInput, 
  NInputNumber, 
  NSelect, 
  NSpin, 
  NCheckbox,
  NTag,
  NPopover,
  NDynamicTags,
  NVirtualList,
  useMessage 
} from 'naive-ui';

const store = useNpkStore();
const message = useMessage();

onMounted(async () => {
  await store.loadLastDirectory();
});

const npkSearchQuery = ref('');
const albumSearchQuery = ref('');

// Coordinates & dimensions reactive variables
const coordsX = ref(0);
const coordsY = ref(0);
const frameWidth = ref(0);
const frameHeight = ref(0);
const targetColorBits = ref('ARGB_8888');

// Zoom state
const zoomScale = ref(1);

// Animation Playback state
const isPlayAnimation = ref(false);
const playInterval = ref<any>(null);
const fps = ref(10); // 10 FPS (100ms per frame)

const startPlayback = () => {
  stopPlayback();
  if (store.sprites.length <= 1) return;
  playInterval.value = setInterval(() => {
    if (store.sprites.length > 0) {
      const nextIndex = (store.selectedSpriteIndex + 1) % store.sprites.length;
      store.selectSprite(nextIndex);
    }
  }, 1000 / fps.value);
};

const stopPlayback = () => {
  if (playInterval.value) {
    clearInterval(playInterval.value);
    playInterval.value = null;
  }
};

watch(isPlayAnimation, (playing) => {
  if (playing) {
    startPlayback();
  } else {
    stopPlayback();
  }
});

watch(() => store.sprites, (newSprites) => {
  if (isPlayAnimation.value) {
    if (newSprites.length > 1) {
      startPlayback();
    } else {
      stopPlayback();
    }
  }
});

onUnmounted(() => {
  stopPlayback();
});

// File input refs
const replaceFileInput = ref<HTMLInputElement | null>(null);
const addFileInput = ref<HTMLInputElement | null>(null);

const colorBitOptions = [
  { label: 'ARGB_8888 (32位 真彩色)', value: 'ARGB_8888' },
  { label: 'ARGB_1555 (16位 1位透明)', value: 'ARGB_1555' },
  { label: 'ARGB_4444 (16位 4位透明)', value: 'ARGB_4444' },
];

// Watch for selected sprite changes
watch(() => store.selectedSprite, (newSprite) => {
  if (newSprite) {
    coordsX.value = newSprite.x;
    coordsY.value = newSprite.y;
    frameWidth.value = newSprite.frameWidth;
    frameHeight.value = newSprite.frameHeight;
  }
}, { immediate: true });

// Global Error Event handler in store：
// 只负责弹一次 toast；错误信息本身常驻在 store.error，由内容区的错误条展示（可复制/手动关闭），
// 各动作会在开始前把它重置为 null，因此连续两次相同错误依然会再次提示。
watch(() => store.error, (newErr) => {
  if (newErr) {
    message.error(newErr);
  }
});

// NPK Tagging logic
const getAutoNpkTags = (name: string): string[] => {
  const tags: string[] = [];
  const lower = name.toLowerCase();
  
  if (lower.startsWith('!')) {
    tags.push('自制补丁');
  } else {
    tags.push('官方资源');
  }
  
  if (lower.includes('swordman') || lower.includes('鬼剑士') || lower.includes('swman')) {
    tags.push('鬼剑士');
  }
  if (lower.includes('fighter') || lower.includes('格斗家')) {
    tags.push('格斗家');
  }
  if (lower.includes('gunner') || lower.includes('神枪手')) {
    tags.push('神枪手');
  }
  if (lower.includes('mage') || lower.includes('魔法师') || lower.includes('法师')) {
    tags.push('魔法师');
  }
  if (lower.includes('priest') || lower.includes('圣职者') || lower.includes('大叔')) {
    tags.push('圣职者');
  }
  if (lower.includes('thief') || lower.includes('暗夜') || lower.includes('刺客')) {
    tags.push('暗夜使者');
  }
  if (lower.includes('common') || lower.includes('通用')) {
    tags.push('通用');
  }
  if (lower.includes('creature') || lower.includes('宠物') || lower.includes('seria') || lower.includes('赛利亚')) {
    tags.push('宠物');
  }
  if (lower.includes('title') || lower.includes('chenghao') || lower.includes('称号')) {
    tags.push('称号');
  }
  if (lower.includes('map') || lower.includes('地图')) {
    tags.push('地图');
  }
  if (lower.includes('interface') || lower.includes('ui') || lower.includes('界面')) {
    tags.push('UI/界面');
  }
  if (lower.includes('monster') || lower.includes('怪物')) {
    tags.push('怪物');
  }
  if (lower.includes('avatar') || lower.includes('时装') || lower.includes('model') || lower.includes('模型')) {
    tags.push('时装');
  }
  if (lower.includes('weapon') || lower.includes('武器') || lower.includes('装扮')) {
    tags.push('时装/武器装扮');
  }
  if (lower.includes('aura') || lower.includes('光环')) {
    tags.push('光环');
  }
  
  // Year matching
  const years = ['2009', '2010', '2011', '2012', '2013', '2014', '2015', '2016', '2017', '2018', '2019', '2020', '2021', '2022', '2023', '2024', '2025', '2026'];
  for (const y of years) {
    if (lower.includes(y)) {
      tags.push(y);
    }
  }
  
  return tags;
};

// Combined tags helper (Auto + Custom)
const getNpkAllTags = (name: string): string[] => {
  const autoTags = getAutoNpkTags(name);
  const customTags = store.npkTagsMap[name] || [];
  return [...new Set([...autoTags, ...customTags])];
};

// Editing custom NPK tags state
const editingNpk = ref('');
const editingTags = ref<string[]>([]);

const startEditingTags = (file: string) => {
  editingNpk.value = file;
  editingTags.value = [...(store.npkTagsMap[file] || [])];
};

const saveCustomTags = async () => {
  if (editingNpk.value) {
    await store.setNpkTags(editingNpk.value, editingTags.value);
    message.success('自定义标签已更新！');
  }
};

// Filtered NPK files computed property (matches both name and all tags!)
const filteredNpkFiles = computed(() => {
  const list = !npkSearchQuery.value ? store.npkFiles : store.npkFiles.filter(name => {
    const q = npkSearchQuery.value.toLowerCase();
    const filenameMatch = name.toLowerCase().includes(q);
    const tagsMatch = getNpkAllTags(name).some(tag => tag.toLowerCase().includes(q));
    return filenameMatch || tagsMatch;
  });
  return list.map(name => ({
    key: name,
    name: name
  }));
});

// Filtered albums computed property (supports filtering by path or tags!)
const filteredAlbums = computed(() => {
  if (!albumSearchQuery.value) return store.albums;
  const q = albumSearchQuery.value.toLowerCase();
  return store.albums.filter(alb => 
    alb.path.toLowerCase().includes(q) || 
    (alb.tags && alb.tags.some(tag => tag.toLowerCase().includes(q)))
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

const copyToClipboard = async (text: string, label: string, echoText = true) => {
  try {
    await navigator.clipboard.writeText(text);
    message.success(echoText ? `已复制${label}：${text}` : `已复制${label}`);
  } catch (err) {
    message.error('复制失败，请重试');
  }
};

// 复制错误条正文：内容就在眼前，不再回显全文
const copyErrorText = () => {
  if (store.error) {
    copyToClipboard(store.error, '错误信息', false);
  }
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

// Actions with messages
// 一律以动作返回值判断成败：store.error 只负责展示（常驻错误条），不代表最近一次操作的结果
const handleSave = async () => {
  if (await store.saveActiveNpk()) {
    message.success("保存成功！");
  }
};

const handleSaveAs = async () => {
  if (await store.saveActiveNpkAs()) {
    message.success("文件另存成功！");
  }
};

const handleExport = async () => {
  if (await store.exportSprite()) {
    message.success("成功导出选中帧！");
  }
};

const handleDeleteSprite = async () => {
  if (await store.deleteSprite()) {
    message.success("成功删除该贴图帧！");
  }
};

const handleSwap = async () => {
  const pathA = getFilename(store.swapPointAPath);
  const pathB = getFilename(store.swapPointBPath);
  if (await store.swapPoints()) {
    message.success(`成功对调外观：${pathA} ↔ ${pathB}！`);
    showSwapHistory.value = true; // Auto-expand history after swap
  }
};

// Swap history UI state
const showSwapHistory = ref(false);

// 历史记录的文件标签：同文件显示一个文件名，跨文件显示 "A ↔ B"
const historyFileLabel = (entry: SwapHistoryEntry): string => {
  const a = entry.npkFileA || entry.npkFile || '';
  const b = entry.npkFileB || entry.npkFile || '';
  return a === b ? a : `${a} ↔ ${b}`;
};

const handleReswap = async (entry: SwapHistoryEntry) => {
  const pathA = getFilename(entry.pathA);
  const pathB = getFilename(entry.pathB);
  if (await store.swapByHistory(entry)) {
    message.success(`已再次对调外观：${pathA} ↔ ${pathB}！`);
  }
};

const handleClearHistory = async () => {
  await store.clearHistory();
  showSwapHistory.value = false;
  message.info('替换历史已清空');
};

const formatHistoryTime = (iso: string): string => {
  try {
    const d = new Date(iso);
    const now = new Date();
    const diffMs = now.getTime() - d.getTime();
    const diffMin = Math.floor(diffMs / 60000);
    const diffHour = Math.floor(diffMin / 60);
    const diffDay = Math.floor(diffHour / 24);
    if (diffMin < 1) return '刚刚';
    if (diffMin < 60) return `${diffMin}分钟前`;
    if (diffHour < 24) return `${diffHour}小时前`;
    if (diffDay < 7) return `${diffDay}天前`;
    return `${d.getMonth() + 1}/${d.getDate()} ${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`;
  } catch {
    return iso;
  }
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
    if (await store.replaceSprite(base64, targetColorBits.value)) {
      message.success("贴图替换完成！");
    }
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
    if (await store.addSprite(base64, targetColorBits.value)) {
      message.success("成功在末尾追加帧贴图！");
    }
    input.value = '';
  };
  reader.readAsDataURL(file);
};
</script>

<style scoped>
.custom-scrollbar::-webkit-scrollbar {
  width: 5px;
  height: 5px;
}
.custom-scrollbar::-webkit-scrollbar-track {
  background: transparent;
}
.custom-scrollbar::-webkit-scrollbar-thumb {
  background: rgba(148, 163, 184, 0.25);
  border-radius: 4px;
}
.custom-scrollbar::-webkit-scrollbar-thumb:hover {
  background: rgba(79, 70, 229, 0.4);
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
