import { createRoot, type Root } from "react-dom/client";

type HotContext = { dispose(callback: () => void): void };

// The serve-only Vite plugin adapts each existing entry to this factory.
// Component boundaries can Fast Refresh; entry invalidation may reload the page.
export function rootFactory(hot?: HotContext): typeof createRoot {
  const roots: Root[] = [];
  hot?.dispose(() => {
    roots.forEach((root) => root.unmount());
    // Public portals also mutate server-rendered rows outside their roots.
    if (typeof document !== "undefined") {
      document.querySelectorAll("tr[data-product-row].is-expanded")
        .forEach((row) => row.classList.remove("is-expanded"));
    }
  });
  return (...args: Parameters<typeof createRoot>) => {
    const root = createRoot(...args);
    roots.push(root);
    return root;
  };
}
