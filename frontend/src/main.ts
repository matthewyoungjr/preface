import "@wailsio/runtime";
import { mount } from "svelte";
import App from "./App.svelte";
import "./lib/ui/theme.css";

mount(App, { target: document.getElementById("app")! });
