<script lang="ts">
  import Icon from "../ui/Icon.svelte";
  import type { Panel } from "./panel";

  interface Props {
    faded: boolean;
    open: Panel | undefined;
    onfocus: () => void;
    ontoggle: (panel: Panel) => void;
    onclose: () => void;
  }

  let { faded, open, onfocus, ontoggle, onclose }: Props = $props();
  let contentsButton: HTMLButtonElement;
  let settingsButton: HTMLButtonElement;

  export function focusButton(panel: Panel) {
    (panel === "contents" ? contentsButton : settingsButton).focus();
  }
</script>

<header class={{ faded }} onfocusin={onfocus}>
  <button type="button" onclick={onclose}><Icon name="back" />Library</button>
  <button type="button" aria-label="Contents" aria-expanded={open === "contents"} bind:this={contentsButton} onclick={() => ontoggle("contents")}>
    <Icon name="contents" />
  </button>
  <button
    type="button"
    class="settings"
    aria-label="Text and theme"
    aria-expanded={open === "settings"}
    bind:this={settingsButton}
    onclick={() => ontoggle("settings")}
  >
    Aa
  </button>
</header>

<style>
  header {
    --wails-draggable: drag;
    display: flex;
    flex: none;
    align-items: center;
    gap: 16px;
    height: 56px;
    padding: 0 20px 0 92px;
    transition: opacity 200ms;
  }

  .faded {
    opacity: 0;
  }

  @media (prefers-reduced-motion: reduce) {
    header {
      transition: none;
    }
  }

  button {
    --wails-draggable: no-drag;
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px;
    border: 0;
    border-radius: 6px;
    background: none;
    color: var(--secondary-text);
    font: inherit;
    font-size: 13px;
    cursor: default;
  }

  .settings {
    margin-left: auto;
    font: 18px/1 var(--book-font);
  }

  button:hover {
    color: var(--ink);
  }

  button[aria-expanded="true"] {
    color: var(--accent);
  }
</style>
