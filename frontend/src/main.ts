import "@wailsio/runtime";
import { mount } from "svelte";
import App from "./App.svelte";
import { loadSettings } from "./lib/ui/settings.svelte";
import "./lib/ui/macos.css";
import "./lib/ui/theme.css";

// The theme must be known before the first paint. Without it, the app still works in Paper.
loadSettings()
  .catch((error) => console.error("load settings", error))
  .finally(() => mount(App, { target: document.getElementById("app")! }));
