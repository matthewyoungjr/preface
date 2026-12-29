<script lang="ts">
  import type { BookSummary } from "../api/library";
  import Button from "../ui/Button.svelte";
  import BookGrid from "./BookGrid.svelte";
  import CurrentBook from "./CurrentBook.svelte";
  import { library } from "./library.svelte";
  import { booksIn, groups } from "./shelf";

  interface Props {
    onopen: (id: string) => void;
    onremove: (book: BookSummary) => void;
    onlist: () => void;
  }

  let { onopen, onremove, onlist }: Props = $props();

  const current = $derived(library.books[0]);
  const group = $derived(groups.find(({ id }) => id === library.group) ?? groups[0]);
  const books = $derived(booksIn(library.books, group.id));
</script>

<CurrentBook book={current} onopen={() => onopen(current.id)} />
<div class="bar">
  {#each groups as { id, name } (id)}
    <button type="button" aria-pressed={id === group.id} onclick={() => (library.group = id)}>{id === "all" ? "All" : name}</button>
  {/each}
  <span class="view"><Button onclick={onlist}>View as list</Button></span>
</div>
{#if books.length > 0}
  <BookGrid label={group.name} {books} onopen={(book) => onopen(book.id)} {onremove} />
{:else}
  <p>No books here yet.</p>
{/if}

<style>
  .bar {
    display: flex;
    align-items: center;
    gap: 20px;
    margin: 56px 0 20px;
  }

  button {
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

  button:is(:hover, [aria-pressed="true"]) {
    color: var(--ink);
  }

  .view {
    margin-left: auto;
  }

  p {
    color: var(--secondary-text);
  }
</style>
