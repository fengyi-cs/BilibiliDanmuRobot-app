import dayjs from "dayjs";
import { resolve } from "path";
import pkg from "./package.json";
import { warpperEnv } from "./build";
import { getPluginsList } from "./build/plugins";
import { include, exclude } from "./build/optimize";
import { UserConfigExport, ConfigEnv, loadEnv, type Plugin } from "vite";

/** 当前执行node命令时文件夹的地址（工作目录） */
const root: string = process.cwd();

/** 路径查找 */
const pathResolve = (dir: string): string => {
  return resolve(__dirname, ".", dir);
};

const webModeWailsStubsPlugin = (): Plugin => {
  const stubApp = pathResolve("src/stubs/wailsApp.ts");
  const stubProgram = pathResolve("src/stubs/wailsProgram.ts");
  const stubRuntime = pathResolve("src/stubs/wailsRuntime.ts");

  return {
    name: "bdr-webmode-wails-stubs",
    enforce: "pre",
    resolveId(id) {
      // Web build (`dist-web`) does not generate `frontend/wailsjs/*`.
      // Redirect any Wails binding imports to local stubs so the build can proceed.
      if (/wailsjs\/go\/main\/App$/.test(id)) return stubApp;
      if (/wailsjs\/go\/main\/Program$/.test(id)) return stubProgram;
      if (/wailsjs\/runtime\/runtime$/.test(id)) return stubRuntime;
      return null;
    }
  };
};

const { dependencies, devDependencies, name, version } = pkg;
const __APP_INFO__ = {
  pkg: { dependencies, devDependencies, name, version },
  lastBuildTime: dayjs(new Date()).format("YYYY-MM-DD HH:mm:ss")
};

export default ({ command, mode }: ConfigEnv): UserConfigExport => {
  const { VITE_CDN, VITE_PORT, VITE_COMPRESSION, VITE_PUBLIC_PATH, VITE_WEB_MODE } =
    warpperEnv(loadEnv(mode, root));
  // `warpperEnv` normalizes "true"/"false" strings into booleans.
  const isWebMode = String(VITE_WEB_MODE) === "true";
  return {
    base: VITE_PUBLIC_PATH,
    root,
    resolve: {
      alias: [
        { find: "@", replacement: pathResolve("src") },
        { find: "@build", replacement: pathResolve("build") }
      ]
    },
    // 服务端渲染
    server: {
      // 是否开启 https
      https: false,
      // 端口号
      port: VITE_PORT,
      host: "0.0.0.0",
      // 本地跨域代理 https://cn.vitejs.dev/config/server-options.html#server-proxy
      proxy: {}
    },
    plugins: isWebMode
      ? [...getPluginsList(command, VITE_CDN, VITE_COMPRESSION), webModeWailsStubsPlugin()]
      : getPluginsList(command, VITE_CDN, VITE_COMPRESSION),
    // https://cn.vitejs.dev/config/dep-optimization-options.html#dep-optimization-options
    optimizeDeps: {
      include,
      exclude
    },
    build: {
      sourcemap: false,
      outDir: isWebMode ? "dist-web" : "dist",
      // 消除打包大小超过500kb警告
      chunkSizeWarningLimit: 4000,
      rollupOptions: {
        input: {
          index: pathResolve("index.html")
        },
        // 静态资源分类打包
        output: {
          chunkFileNames: "static/js/[name]-[hash].js",
          entryFileNames: "static/js/[name]-[hash].js",
          assetFileNames: "static/[ext]/[name]-[hash].[ext]"
        }
      }
    },
    define: {
      __INTLIFY_PROD_DEVTOOLS__: false,
      __APP_INFO__: JSON.stringify(__APP_INFO__)
    }
  };
};
