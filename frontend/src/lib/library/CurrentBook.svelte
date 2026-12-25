<script lang="ts">
  import type { BookSummary } from "../api/library";
  import BookCover from "./BookCover.svelte";

  let { book }: { book: BookSummary } = $props();

  const byline = $derived([book.title, book.author].filter(Boolean).join(", "));
</script>

<section aria-label="Current book">
  <div class="cover"><BookCover {book} /></div>
  <div class="details">
    {#if book.quote}
      <p class="lead">{book.quote}…</p>
      <p>{byline}</p>
      <p>{book.chapter}</p>
    {:else}
      <h1 class="lead">{book.title}</h1>
      <p>{book.author}</p>
    {/if}
  </div>
</section>

<style>
  section {
    display: flex;
    align-items: center;
    gap: 64px;
  }

  .cover {
    flex: none;
    width: 208px;
  }

  .details {
    max-width: 760px;
    color: var(--secondary-text);
  }

  .lead {
    margin-bottom: 24px;
    color: var(--ink);
    font: 400 32px/1.35 var(--book-font);
    overflow-wrap: anywhere;
  }
</style>
