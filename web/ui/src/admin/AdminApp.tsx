import { useEffect, useState } from "react";
import { Alert, Button, ConfigProvider, Layout, Menu, Select, Space, Typography } from "antd";
import { useLocation, useNavigate } from "react-router";
import { authProvider, useAdminIdentity } from "./AdminProviders";
import { api, setAPILocale } from "./api";
import { adminPages } from "./adminPages";
import { adminText, openNavigationText, unavailablePageText } from "./shellText";
import { availableAdminPages, requestedAdminPage, resolveActiveAdminPage } from "./navigation";
import {
  ADMIN_LOCALE_OPTIONS,
  antDesignLocale,
  isAdminLocale,
  normalizeAdminLocale,
  type AdminLocale,
} from "./locales";
import type { SystemHealth } from "./types";

function messageFrom(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

function initialLocale(): AdminLocale {
  const saved = window.localStorage.getItem("prods-admin-locale");
  if (isAdminLocale(saved)) return saved;
  return normalizeAdminLocale(document.documentElement.lang);
}

// Stateful shell only. Mounting, page definitions and copy live separately.
export function AdminApp() {
  const [locale, setLocale] = useState<AdminLocale>(initialLocale);
  const [message, setMessage] = useState<string>();
  const [error, setError] = useState<string>();
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const identity = useAdminIdentity();
  const location = useLocation();
  const navigate = useNavigate();
  const requestedTab = requestedAdminPage(location.pathname);
  const availablePages = availableAdminPages(identity.capabilities);
  const activeTab = resolveActiveAdminPage(requestedTab, availablePages);
  const setActiveTab = (page: string) => { setMessage(undefined); setError(undefined); void navigate(`/${page}`); };
  const [systemHealth, setSystemHealth] = useState<SystemHealth>();
  const text = adminText[locale];
  const showMessage = (next: string) => {
    setError(undefined);
    setMessage(next);
  };
  const showError = (next: unknown) => {
    setError(messageFrom(next));
  };
  const logout = async () => {
    try { await authProvider.logout({}); } catch (error) { showError(error); }
  };

  useEffect(() => {
    document.documentElement.lang = locale;
    window.localStorage.setItem("prods-admin-locale", locale);
    setAPILocale(locale);
  }, [locale]);

  // Preserve the existing mount-only check and critical-health redirect.
  useEffect(() => {
    let cancelled = false;
    if (!identity.capabilities["system.manage"]) return;
    void api<SystemHealth>("/admin/api/system/health")
      .then((health) => {
        if (cancelled) return;
        setSystemHealth(health);
        if (health.status === "Critical") setActiveTab("health");
      })
      .catch(() => {
        // The panel exposes the actionable error when the user opens it.
      });
    return () => { cancelled = true; };
  }, []);

  const pages = adminPages.filter((page) => availablePages.includes(page.key));
  const activePage = pages.find((page) => page.key === activeTab);
  const ActivePanel = activePage?.Component;

  return (
    <ConfigProvider
      locale={antDesignLocale(locale)}
      theme={{ token: { colorPrimary: "#147985", borderRadius: 6, colorBgLayout: "#f2f5f7" } }}
    >
      <Layout className="admin-shell">
        <Layout.Sider
          className="admin-sidebar"
          width={248}
          breakpoint="lg"
          collapsedWidth={0}
          collapsed={sidebarCollapsed}
          onCollapse={setSidebarCollapsed}
          trigger={null}
        >
          <div className="sidebar-brand">
            <Typography.Title level={2} className="brand-title">Prods</Typography.Title>
            <Typography.Text className="brand-subtitle">{text.subtitle}</Typography.Text>
          </div>
          <Menu
            className="admin-menu"
            theme="dark"
            mode="inline"
            selectedKeys={activeTab ? [activeTab] : []}
            items={pages.map(({ key, labelKey }) => ({ key, label: text[labelKey] }))}
            onClick={({ key }) => {
              setActiveTab(key);
              if (window.matchMedia("(max-width: 991px)").matches) setSidebarCollapsed(true);
            }}
          />
        </Layout.Sider>
        <Layout className="admin-main">
          <Layout.Header className="admin-header">
            <div className="header-content">
              <Space size="small">
                <Button
                  className="sidebar-toggle"
                  type="text"
                  aria-label={openNavigationText[locale]}
                  onClick={() => setSidebarCollapsed((collapsed) => !collapsed)}
                >☰</Button>
                <Typography.Title level={4} className="section-title">
                  {activePage ? text[activePage.labelKey] : "Admin"}
                </Typography.Title>
              </Space>
              <Space className="header-actions">
                <Select aria-label={text.language} value={locale} onChange={setLocale} options={[...ADMIN_LOCALE_OPTIONS]} />
                <Button onClick={() => void logout()}>{text.signOut}</Button>
              </Space>
            </div>
          </Layout.Header>
          <Layout.Content className="content">
            <Space direction="vertical" size="middle" className="panel-stack">
              {message && <Alert closable type="success" showIcon message={message} onClose={() => setMessage(undefined)} />}
              {error && (
                <Alert closable type="error" showIcon message={text.requestFailed} description={error} onClose={() => setError(undefined)} />
              )}
              {systemHealth?.status === "Warning" && (
                <Alert
                  type="warning"
                  showIcon
                  message={text.healthWarning}
                  description={text.healthWarningDescription}
                  action={<Button size="small" onClick={() => setActiveTab("health")}>{text.health}</Button>}
                />
              )}
              {!activeTab && <Alert type="warning" title={unavailablePageText[locale]} />}
              {ActivePanel && <ActivePanel locale={locale} onError={showError} onMessage={showMessage} />}
            </Space>
          </Layout.Content>
        </Layout>
      </Layout>
    </ConfigProvider>
  );
}
