<script lang="ts">
  import { Status, type BookSummary } from "../api/library";
  import Popup from "../reader/Popup.svelte";
  import { library } from "./library.svelte";

  interface Props {
    book: BookSummary;
    /** The button that opened the menu. */
    opener: HTMLElement;
    onremove: () => void;
    onclose: () => void;
  }

  let { book, opener, onremove, onclose }: Props = $props();
  let menu: HTMLElement;
  let failed = $state(false);

  const marks = $derived(
    book.status === Status.Finished
      ? { [Status.Unread]: "Mark as unread", [Status.Reading]: "Mark as reading" }
      : { [Status.Finished]: "Mark as finished" },
  );

  $effect(() => menu.querySelector("button")?.focus());

  function close() {
    opener.focus({ preventScroll: true });
    onclose();
  }

  async function mark(status: string) {
    if (await isSaved(library.setStatus(book.id, status as Status))) {
      close();
    }
  }

  async function isSaved(change: Promise<void>): Promise<boolean> {
    failed = false;
    try {
      await change;
    } catch (error) {
      console.error("change book", error);
      failed = true;
    }
    return !failed;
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
    {#each Object.entries(marks) as [status, name] (status)}
      <button type="button" onclick={() => mark(status)}>{name}</button>
    {/each}
    <fieldset>
      <legend>Collections</legend>
      {#each library.collections as { id, name } (id)}
        <label>
          <input
            type="checkbox"
            checked={book.collections?.includes(id)}
            onchange={(event) => isSaved(library.putInCollection(id, book.id, event.currentTarget.checked))}
          />
          <span>{name}</span>
        </label>
      {:else}
        <p>Make one in the left column first.</p>
      {/each}
    </fieldset>
    <button type="button" class="remove" onclick={onremove}>Remove from library</button>
    {#if failed}
      <p class="failed" role="alert">This change couldn’t be saved. Try again.</p>
    {/if}
  </div>
</Popup>

<style>
  .menu {
    padding: 6px;
  }

  button,
  label {
    display: flex;
    align-items: center;
    gap: 10px;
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

  button:hover,
  label:hover {
    background: var(--line);
  }

  .remove {
    color: var(--danger);
  }

  fieldset {
    overflow-y: auto;
    max-height: 240px;
    margin: 6px 0;
    padding: 6px 0;
    border: solid var(--line);
    border-width: 1px 0;
  }

  legend {
    float: left;
    width: 100%;
    padding: 4px 10px;
    color: var(--secondary-text);
    font-size: 12px;
  }

  span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  input {
    flex: none;
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--accent);
  }

  p {
    clear: both;
    padding: 6px 10px;
    color: var(--secondary-text);
    font-size: 13px;
  }

  .failed {
    color: var(--danger);
  }
</style>
