<script lang="ts">
  import type { BookSummary } from "../api/library";
  import BookGrid from "./BookGrid.svelte";
  import CurrentBook from "./CurrentBook.svelte";
  import RemoveBook from "./RemoveBook.svelte";

  let { books }: { books: BookSummary[] } = $props();
  let removing = $state<BookSummary>();
</script>

<CurrentBook book={books[0]} />
<div><BookGrid {books} onremove={(book) => (removing = book)} /></div>
{#if removing}
  <RemoveBook book={removing} onclose={() => (removing = undefined)} />
{/if}

<style>
  div {
    margin-top: 64px;
  }
</style>
