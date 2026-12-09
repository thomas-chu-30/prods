import react from "@vitejs/plugin-react";
import { fileURLToPath } from "node:url";
import { defineConfig, type Plugin } from "vite";

const here = fileURLToPath(new URL(".", import.meta.url));

function entryRoots(): Plugin {
  return {
    name: "prods-dev-entry-roots",
    apply: "serve",
    enforce: "pre",
    transform(source, id) {
      if (!/\/src\/(admin|public|system)\/main\.tsx$/.test(id.replaceAll("\\", "/").split("?")[0])) return;
      const original = 'import { createRoot } from "react-dom/client";';
      if (!source.includes(original)) this.error("UI entry createRoot import changed; update the development root adapter");
      // Adapt only served modules. Production sources/bundles remain untouched.
      return source.replace(original, 'import { rootFactory } from "../dev/roots";\nconst createRoot = rootFactory(import.meta.hot);');
    },
  };
}

export default defineConfig(({ command }) => {
  if (command !== "serve") throw new Error("Use the system/public/admin configs for production builds");
  return {
    root: here,
    base: "/__dev/",
    appType: "custom",
    plugins: [entryRoots(), react()],
    // Do not inherit the library configs' production NODE_ENV define.
    server: {
      host: "127.0.0.1",
      port: 5173,
      strictPort: true,
      origin: "http://127.0.0.1:8081",
      cors: false,
      hmr: { host: "127.0.0.1", clientPort: 8081 },
      fs: { strict: true, allow: [here] },
    },
    optimizeDeps: { include: ["react", "react-dom/client", "react/jsx-dev-runtime"] },
  };
});
