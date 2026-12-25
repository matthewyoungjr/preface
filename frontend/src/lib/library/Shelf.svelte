<script lang="ts">
  import type { BookSummary } from "../api/library";
  import BookGrid from "./BookGrid.svelte";
  import CurrentBook from "./CurrentBook.svelte";
  import RemoveBook from "./RemoveBook.svelte";

  let { books, onopen }: { books: BookSummary[]; onopen: (id: string) => void } = $props();
  let removing = $state<BookSummary>();
</script>

<CurrentBook book={books[0]} onopen={() => onopen(books[0].id)} />
<div><BookGrid {books} onopen={(book) => onopen(book.id)} onremove={(book) => (removing = book)} /></div>
{#if removing}
  <RemoveBook book={removing} onclose={() => (removing = undefined)} />
{/if}

<style>
  div {
    margin-top: 64px;
  }
</style>
