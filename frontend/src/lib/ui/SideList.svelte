<script lang="ts">
  interface Item {
    id: string;
    name: string;
    hint?: string;
  }

  interface Props {
    label: string;
    items: Item[];
    current: string;
    onselect: (id: string) => void;
  }

  let { label, items, current, onselect }: Props = $props();
  let nav: HTMLElement;

  export function focus() {
    nav.querySelector("button")?.focus();
  }
</script>

<nav aria-label={label} bind:this={nav}>
  {#each items as { id, name, hint } (id)}
    <button type="button" aria-current={id === current ? "true" : undefined} onclick={() => onselect(id)}>
      {name}
      {#if hint}
        <span>{hint}</span>
      {/if}
    </button>
  {/each}
</nav>

<style>
  button {
    display: block;
    width: 100%;
    margin-bottom: 2px;
    padding: 12px;
    border: 0;
    border-radius: 8px;
    background: none;
    color: var(--ink);
    font: inherit;
    text-align: left;
    overflow-wrap: anywhere;
    cursor: default;
  }

  button[aria-current] {
    background: var(--line);
  }

  span {
    display: block;
    color: var(--secondary-text);
    font-size: 12px;
  }

  button[aria-current] span {
    color: var(--ink);
  }
</style>
