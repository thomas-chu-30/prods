import { pageCapabilities } from "./resources";

export type AdminPageKey = keyof typeof pageCapabilities;

// Keep pathname semantics unchanged: only the first leading slash is removed.
// Nested, trailing-slash and unknown paths must not silently select another page.
export function requestedAdminPage(pathname: string): string {
  return pathname.replace(/^\//, "") || "catalog";
}

export function availableAdminPages(capabilities: Record<string, boolean>): AdminPageKey[] {
  return Object.keys(pageCapabilities).filter((page) =>
    pageCapabilities[page].every((capability) => capabilities[capability]),
  );
}

export function resolveActiveAdminPage(requested: string, available: readonly string[]): string {
  return available.includes(requested) ? requested : "";
}
