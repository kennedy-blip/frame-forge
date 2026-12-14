import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import { VitePWA } from 'vite-plugin-pwa';
export default defineConfig({plugins:[vue(),VitePWA({registerType:'prompt',includeAssets:['icons/*.svg'],manifest:{name:'FRAME-FORGE',short_name:'FRAME-FORGE',display:'standalone',start_url:'/',background_color:'#080b12',theme_color:'#080b12',icons:[]},workbox:{globPatterns:['**/*.{js,css,html,svg,png,woff2}']}})]});
