import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import { readFileSync } from "fs";
import { resolve } from "path";

// 读取版本信息
const versionInfo = JSON.parse(readFileSync(resolve(__dirname, "version.json"), "utf-8"));

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue()],

  // 生产构建优化
  build: {
    // CSS 按组件分割，减小首屏 CSS 体积
    cssCodeSplit: true,
    // Wails 内置 Chromium，目标设为 es2020 无需兼容旧浏览器
    target: 'es2020',
    // 生产环境不生成 sourcemap，减小 bundle 体积
    sourcemap: false,
    // 模块预加载：Wails 使用现代 Chromium，无需 polyfill
    modulePreload: {
      polyfill: false,
    },
    rollupOptions: {
      output: {
        // 将 Vue 运行时分离为独立 chunk，利用缓存
        manualChunks: {
          'vue-vendor': ['vue'],
        },
      },
    },
  },

  // 允许局域网内所有设备访问开发服务器
  server: {
    host: "0.0.0.0",
    port: 5173,
  },

  // 定义环境变量（注入版本信息）
  define: {
    "import.meta.env.VITE_APP_VERSION": JSON.stringify(versionInfo.version),
    "import.meta.env.VITE_APP_NAME": JSON.stringify(versionInfo.name),
    "import.meta.env.VITE_APP_DESCRIPTION": JSON.stringify(versionInfo.description),
    "import.meta.env.VITE_APP_AUTHOR": JSON.stringify(versionInfo.author),
    "import.meta.env.VITE_APP_REPOSITORY_URL": JSON.stringify(versionInfo.repository.url),
    "import.meta.env.VITE_APP_LICENSE": JSON.stringify(versionInfo.license),
    "import.meta.env.VITE_APP_BUILD_DATE": JSON.stringify(versionInfo.build.date),
  },
});
