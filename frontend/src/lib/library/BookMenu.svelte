<script lang="ts">
  import type { BookSummary, Status } from "../api/library";
  import Popup from "../reader/Popup.svelte";
  import { notSaved } from "../ui/messages";
  import CollectionChoice from "./CollectionChoice.svelte";
  import { library } from "./library.svelte";
  import { marksFor } from "./shelf";

  interface Props {
    book: BookSummary;
    /** The button that opened the menu. */
    opener: HTMLElement;
    ondetails: () => void;
    onremove: () => void;
    onclose: () => void;
  }

  let { book, opener, ondetails, onremove, onclose }: Props = $props();
  let menu: HTMLElement;
  let failed = $state(false);

  $effect(() => menu.querySelector("button")?.focus());

  function close() {
    opener.focus({ preventScroll: true });
    onclose();
  }

  async function mark(status: string) {
    failed = false;
    try {
      await library.setStatus(book.id, status as Status);
      close();
    } catch (error) {
      console.error("mark book", error);
      failed = true;
    }
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key === "Escape") {
      event.preventDefault();
      close();
    }
  }

  function handlePress(event: PointerEvent) {
    const target = event.target as Node;
    if (!menu.contains(target) && !opener.contains(target)) {
      onclose();
    }
  }

  /** The menu does not move with the page. Its own list can scroll. */
  function handleScroll(event: Event) {
    if (!menu.contains(event.target as Node)) {
      onclose();
    }
  }
</script>

<svelte:window onkeydown={handleKey} onpointerdown={handlePress} onscrollcapture={handleScroll} onresize={onclose} />

<Popup label="Options for {book.title}" anchor={opener.getBoundingClientRect()} width={260}>
  <div class="menu" bind:this={menu}>
    <button type="button" onclick={ondetails}>Book details</button>
    {#each marksFor(book.status) as { status, name } (status)}
      <button type="button" onclick={() => mark(status)}>{name}</button>
    {/each}
    <div class="collections"><CollectionChoice {book} look="list" /></div>
    <button type="button" class="remove" onclick={onremove}>Remove from library</button>
    {#if failed}
      <p class="failed" role="alert">{notSaved}</p>
    {/if}
  </div>
</Popup>

<style>
  .menu {
    padding: 6px;
  }

  button {
    display: block;
    width: 100%;
    padding: 8px 10px;
    border: 0;
    border-radius: 8px;
    background: none;
    color: var(--ink);
    font: inherit;
    text-align: left;
    cursor: default;
  }

  button:hover {
    background: var(--line);
  }

  .remove {
    color: var(--danger);
  }

  .collections {
    margin: 6px 0;
    border: solid var(--line);
    border-width: 1px 0;
  }

  .failed {
    padding: 6px 10px;
    color: var(--danger);
    font-size: 13px;
  }
</style>
