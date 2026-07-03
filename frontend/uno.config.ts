import { defineConfig, presetUno, presetAttributify, presetIcons } from 'unocss';

export default defineConfig({
  presets: [
    presetUno(),
    presetAttributify(),
    presetIcons({
      scale: 1.2,
      cdn: 'https://esm.sh/',
    }),
  ],
  theme: {
    colors: {
      brand: {
        bg: '#f8fafc',         // slate 50
        sidebar: '#f1f5f9',    // slate 100
        card: '#ffffff',       // pure white
        primary: '#4f46e5',    // indigo 600
        secondary: '#6366f1',  // indigo 500
        accent: '#f59e0b',     // amber 500
        success: '#10b981',    // emerald 500
        border: '#e2e8f0',     // slate 200
        text: '#0f172a',       // slate 900
        textMuted: '#64748b',  // slate 500
      }
    }
  },
  shortcuts: {
    'btn-primary': 'px-4 py-2 bg-brand-primary hover:bg-brand-secondary text-white rounded-lg font-medium transition-all duration-200 shadow-sm hover:shadow shadow-brand-primary/15 flex items-center gap-2 cursor-pointer border-none',
    'btn-secondary': 'px-4 py-2 bg-white hover:bg-slate-50 text-brand-text rounded-lg border border-brand-border hover:border-slate-400 transition-all duration-200 flex items-center gap-2 cursor-pointer shadow-sm',
    'btn-danger': 'px-4 py-2 bg-red-600 hover:bg-red-500 text-white rounded-lg transition-all duration-200 flex items-center gap-2 cursor-pointer border-none shadow-sm',
    'card': 'bg-brand-card border border-brand-border rounded-xl p-4 shadow-[0_2px_8px_rgba(0,0,0,0.04)]',
    'input-field': 'px-3 py-2 bg-white border border-brand-border focus:border-brand-primary focus:ring-2 focus:ring-brand-primary/10 text-brand-text rounded-lg outline-none transition-all duration-150',
    'flex-center': 'flex items-center justify-center',
  }
});
