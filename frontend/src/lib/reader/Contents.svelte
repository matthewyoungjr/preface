<script lang="ts">
  import type { OpenedEntry } from "../api/reader";

  interface Props {
    entries: OpenedEntry[];
    current: number;
    onselect: (entry: OpenedEntry) => void;
  }

  let { entries, current, onselect }: Props = $props();
  let list: HTMLElement;

  // Start at the current chapter, or a long list would open far away from it.
  $effect(() => {
    const button = list.querySelector<HTMLElement>("[aria-current]") ?? list.querySelector("button");
    button?.focus();
    button?.scrollIntoView({ block: "center" });
  });

  $effect(() => list.children[current]?.scrollIntoView({ block: "nearest" }));
</script>

<nav aria-labelledby="contents-title">
  <h2 id="contents-title">Contents</h2>
  {#if entries.length === 0}
    <p>This book has no table of contents.</p>
  {/if}
  <ul bind:this={list}>
    {#each entries as entry, i (entry)}
      <li style:padding-left="{Math.min(entry.depth, 4) * 14}px">
        <button type="button" aria-current={i === current ? "true" : undefined} onclick={() => onselect(entry)}>
          {entry.title}
        </button>
      </li>
    {/each}
  </ul>
</nav>

<style>
  nav {
    flex: none;
    overflow-y: auto;
    width: 296px;
    padding: 16px 12px 24px;
    border-right: 1px solid var(--line);
  }

  h2,
  p {
    padding: 0 16px 20px;
    font-size: 13px;
    font-weight: 600;
  }

  p {
    color: var(--secondary-text);
    font-weight: 400;
  }

  ul {
    list-style: none;
  }

  button {
    width: 100%;
    padding: 7px 16px;
    border: 0;
    border-radius: 8px;
    background: none;
    color: var(--secondary-text);
    font: 15px/1.35 var(--book-font);
    text-align: left;
    overflow-wrap: anywhere;
    cursor: default;
  }

  button:hover {
    color: var(--ink);
  }

  button:focus-visible {
    outline-offset: -2px;
  }

  button[aria-current] {
    background: var(--line);
    color: var(--ink);
  }
</style>
