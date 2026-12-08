import { describe, expect, it } from "vitest";
import { availableAdminPages, requestedAdminPage, resolveActiveAdminPage } from "./navigation";
import { pageCapabilities } from "./resources";

describe("admin navigation", () => {
  it("defaults only the root pathname to catalog", () => {
    expect(requestedAdminPage("/")).toBe("catalog");
    expect(requestedAdminPage("/catalog")).toBe("catalog");
    expect(requestedAdminPage("/product-bulk")).toBe("product-bulk");
    expect(requestedAdminPage("/catalog/")).toBe("catalog/");
    expect(requestedAdminPage("/catalog/123")).toBe("catalog/123");
  });

  it("denies all pages when no capabilities are present", () => {
    expect(availableAdminPages({})).toEqual([]);
  });

  it("shows catalog and taxonomy to a catalog viewer, not write-only pages", () => {
    expect(availableAdminPages({ "catalog.view": true })).toEqual(["catalog", "taxonomy"]);
  });

  it("requires both RFQ and audit capabilities for the activity page", () => {
    expect(availableAdminPages({ "rfq.view": true })).not.toContain("activity");
    expect(availableAdminPages({ "audit.view": true })).not.toContain("activity");
    expect(availableAdminPages({ "rfq.view": true, "audit.view": true })).toContain("activity");
  });

  it("preserves resource capability ordering when all permissions are available", () => {
    const capabilities = Object.fromEntries(Object.values(pageCapabilities).flat().map((key) => [key, true]));
    expect(availableAdminPages(capabilities)).toEqual(Object.keys(pageCapabilities));
  });

  it("does not redirect unknown or unauthorized paths to the first allowed page", () => {
    const available = availableAdminPages({ "system.manage": true });
    expect(resolveActiveAdminPage("health", available)).toBe("health");
    expect(resolveActiveAdminPage("catalog", available)).toBe("");
    expect(resolveActiveAdminPage("unknown", available)).toBe("");
    expect(resolveActiveAdminPage(requestedAdminPage("/"), available)).toBe("");
  });
});
