<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    current: "library" | "notebook" | "settings" | undefined;
    onlibrary: () => void;
    onnotebook: () => void;
    onsettings: () => void;
    /** The button on the right. */
    children?: Snippet;
  }

  let { current, onlibrary, onnotebook, onsettings, children }: Props = $props();
</script>

<header>
  <nav>
    <button type="button" aria-current={current === "library" ? "page" : undefined} onclick={onlibrary}>Library</button>
    <button type="button" aria-current={current === "notebook" ? "page" : undefined} onclick={onnotebook}>Notebook</button>
    <button type="button" aria-current={current === "settings" ? "page" : undefined} onclick={onsettings}>Settings</button>
  </nav>
  {@render children?.()}
</header>

<style>
  header {
    --wails-draggable: drag;
    display: flex;
    flex: none;
    align-items: center;
    justify-content: space-between;
    height: 56px;
    padding: 0 32px 0 calc(var(--window-buttons) + 6px);
  }

  header :global(button) {
    --wails-draggable: no-drag;
  }

  nav {
    display: flex;
    gap: 18px;
  }

  nav button {
    padding: 4px 0;
    border: 0;
    border-radius: 4px;
    background: none;
    color: var(--secondary-text);
    font: inherit;
    font-size: 13px;
    font-weight: 500;
    cursor: default;
  }

  nav button:is(:hover, [aria-current]) {
    color: var(--ink);
  }
</style>
