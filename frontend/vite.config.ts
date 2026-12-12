import { defineConfig } from "vite";
import uni from "@dcloudio/vite-plugin-uni";
import { cpSync, existsSync } from "node:fs";
import { fileURLToPath, URL } from "node:url";

const publicRoot = fileURLToPath(new URL("./public", import.meta.url));
const h5Output = fileURLToPath(new URL("./dist/build/h5", import.meta.url));

// uni-app 默认把 src/static 放到 /static；这里把 public 文件补到 H5 站点根目录
function copyPublicRootFiles() {
  return {
    name: "copy-public-root-files",
    apply: "build" as const,
    closeBundle() {
      if (process.env.UNI_PLATFORM !== "h5" || !existsSync(publicRoot)) return;
      cpSync(publicRoot, h5Output, { recursive: true });
    },
  };
}

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [uni(), copyPublicRootFiles()],
});
