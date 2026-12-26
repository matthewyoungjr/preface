<script module lang="ts">
  /** What the buttons can open. */
  export type Panel = "side" | "search" | "settings";
</script>

<script lang="ts">
  import Icon from "../ui/Icon.svelte";

  interface Props {
    faded: boolean;
    open: Panel | undefined;
    canSearch: boolean;
    /** True when the pages on screen have a bookmark. */
    bookmarked: boolean;
    onfocus: () => void;
    ontoggle: (panel: Panel) => void;
    onbookmark: () => void;
    onclose: () => void;
  }

  let { faded, open, canSearch, bookmarked, onfocus, ontoggle, onbookmark, onclose }: Props = $props();
  let sideButton: HTMLButtonElement;
  let searchButton = $state<HTMLButtonElement>();
  let settingsButton: HTMLButtonElement;

  export function focusButton(panel: Panel) {
    const buttons = { side: sideButton, search: searchButton, settings: settingsButton };
    buttons[panel]?.focus();
  }
</script>

<header class={{ faded }} onfocusin={onfocus}>
  <button type="button" onclick={onclose}><Icon name="back" />Library</button>
  <button
    type="button"
    class="side"
    aria-label="Contents and notes"
    aria-expanded={open === "side"}
    bind:this={sideButton}
    onclick={() => ontoggle("side")}
  >
    <Icon name="contents" />
  </button>
  {#if canSearch}
    <button type="button" aria-label="Search" aria-expanded={open === "search"} bind:this={searchButton} onclick={() => ontoggle("search")}>
      <Icon name="search" />
    </button>
  {/if}
  <button type="button" aria-label="Bookmark this page" aria-pressed={bookmarked} onclick={onbookmark}>
    <Icon name="bookmark" filled={bookmarked} />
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
    padding: 0 20px 0 var(--window-buttons);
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

  .side {
    margin-right: auto;
  }

  .settings {
    font: 18px/1 var(--book-font);
  }

  button:hover {
    color: var(--ink);
  }

  button:is([aria-expanded="true"], [aria-pressed="true"]) {
    color: var(--accent);
  }
</style>
