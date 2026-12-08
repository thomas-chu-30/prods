import { createRoot } from "react-dom/client";
import { AdminApp } from "./AdminApp";
import { AdminProviders } from "./AdminProviders";
import { LoginPage } from "./LoginPage";
import "./style.css";

const root = document.getElementById("admin-root");
if (root) createRoot(root).render(<AdminProviders><AdminApp /></AdminProviders>);
const loginRoot = document.getElementById("admin-login-root");
if (loginRoot) createRoot(loginRoot).render(<LoginPage root={loginRoot} />);
