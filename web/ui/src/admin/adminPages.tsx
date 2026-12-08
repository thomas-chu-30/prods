import type { ComponentType } from "react";
import { AccessPanel } from "./AccessPanel";
import { ActivityPanel } from "./ActivityPanel";
import { BackupPanel } from "./BackupPanel";
import { CatalogPanel } from "./CatalogPanel";
import { HealthPanel } from "./HealthPanel";
import { ImportPanel } from "./ImportPanel";
import { JobsPanel } from "./JobsPanel";
import { ListingProfilesPanel } from "./ListingProfilesPanel";
import { ProductBulkPanel } from "./ProductBulkPanel";
import { PublicCopyPanel } from "./PublicCopyPanel";
import { SettingsPanel } from "./SettingsPanel";
import { TaxonomyPanel } from "./TaxonomyPanel";
import { TrafficPanel } from "./TrafficPanel";
import { WebsitePanel } from "./WebsitePanel";
import type { AdminLocale } from "./locales";
import type { AdminPageKey } from "./navigation";
import type { AdminShellText } from "./shellText";

export type AdminPanelProps = {
  locale: AdminLocale;
  onError: (error: unknown) => void;
  onMessage: (message: string) => void;
};

type AdminPage = {
  key: AdminPageKey;
  labelKey: keyof AdminShellText;
  Component: ComponentType<AdminPanelProps>;
};

// Preserve menu order. Both menu labels and active content use this registry.
// Authorization remains in resources.ts and on the server, not in components.
export const adminPages: readonly AdminPage[] = [
  { key: "catalog", labelKey: "catalog", Component: CatalogPanel },
  { key: "taxonomy", labelKey: "taxonomy", Component: TaxonomyPanel },
  { key: "imports", labelKey: "imports", Component: ImportPanel },
  { key: "product-bulk", labelKey: "productBulk", Component: ProductBulkPanel },
  { key: "jobs", labelKey: "jobs", Component: JobsPanel },
  { key: "website", labelKey: "website", Component: WebsitePanel },
  { key: "listing-profiles", labelKey: "listingProfiles", Component: ListingProfilesPanel },
  { key: "public-copy", labelKey: "publicCopy", Component: PublicCopyPanel },
  { key: "access", labelKey: "access", Component: AccessPanel },
  { key: "activity", labelKey: "activity", Component: ActivityPanel },
  { key: "settings", labelKey: "settings", Component: SettingsPanel },
  { key: "health", labelKey: "health", Component: HealthPanel },
  { key: "backups", labelKey: "backups", Component: BackupPanel },
  { key: "traffic", labelKey: "traffic", Component: TrafficPanel },
];
