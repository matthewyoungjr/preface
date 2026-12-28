<script lang="ts">
  import type { Snippet } from "svelte";

  let { contents, notes }: { contents: Snippet; notes: Snippet } = $props();
  let panel: HTMLElement;
  let tab = $state<"contents" | "notes">("contents");

  $effect(() => panel.querySelector("button")?.focus());
</script>

<aside aria-label="Contents and notes" bind:this={panel}>
  <div class="tabs">
    <button type="button" aria-pressed={tab === "contents"} onclick={() => (tab = "contents")}>Contents</button>
    <button type="button" aria-pressed={tab === "notes"} onclick={() => (tab = "notes")}>Notes</button>
  </div>
  <div class="list">
    {@render (tab === "contents" ? contents : notes)()}
  </div>
</aside>

<style>
  aside {
    display: flex;
    flex: none;
    flex-direction: column;
    width: 296px;
    border-right: 1px solid var(--line);
    animation: slide-in var(--soft);
  }

  .tabs {
    display: flex;
    flex: none;
    gap: 20px;
    padding: 10px 28px;
  }

  button {
    padding: 6px 0;
    border: 0;
    border-radius: 4px;
    background: none;
    color: var(--secondary-text);
    font: inherit;
    font-size: 13px;
    font-weight: 600;
    cursor: default;
  }

  button:is(:hover, [aria-pressed="true"]) {
    color: var(--ink);
  }

  .list {
    flex: 1;
    overflow-y: auto;
    padding: 4px 12px 24px;
  }
</style>
