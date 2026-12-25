<script lang="ts">
  import { coverAddress, type BookSummary } from "../api/library";

  let { book }: { book: BookSummary } = $props();
</script>

<div class="frame">
  {#if book.hasCover}
    <img src={coverAddress(book.id)} alt={book.title} />
  {:else}
    <div class="title">{book.title}</div>
  {/if}
</div>

<style>
  /* Covers have many shapes. Each one shows whole and stands on the same line. */
  .frame {
    position: relative;
    width: 100%;
    aspect-ratio: 2 / 3;
  }

  img,
  .title {
    border-radius: 4px;
    box-shadow: 0 4px 14px var(--shadow);
  }

  img {
    position: absolute;
    bottom: 0;
    left: 0;
    max-width: 100%;
    max-height: 100%;
  }

  .title {
    overflow: hidden;
    width: 100%;
    height: 100%;
    padding: 12px;
    background: var(--accent);
    color: var(--on-colour);
    font: 15px/1.25 var(--book-font);
    overflow-wrap: break-word;
  }
</style>
