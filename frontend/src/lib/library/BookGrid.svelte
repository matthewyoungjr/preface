<script lang="ts">
  import type { BookSummary } from "../api/library";
  import Button from "../ui/Button.svelte";
  import BookCover from "./BookCover.svelte";

  interface Props {
    books: BookSummary[];
    onremove: (book: BookSummary) => void;
  }

  let { books, onremove }: Props = $props();
</script>

<ul aria-label="All books">
  {#each books as book (book.id)}
    <li>
      <BookCover {book} />
      <p class="author">{book.author}</p>
      <div class="status">
        <span>{book.started ? `${book.percent}%` : "Not started"}</span>
        <span class="remove">
          <Button look="danger-text" aria-label="Remove {book.title}" onclick={() => onremove(book)}>Remove</Button>
        </span>
      </div>
    </li>
  {/each}
</ul>

<style>
  ul {
    display: grid;
    grid-template-columns: repeat(auto-fill, 136px);
    gap: 32px 24px;
    list-style: none;
  }

  .author {
    overflow: hidden;
    margin-top: 12px;
    font-size: 13px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .status {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    color: var(--secondary-text);
    font-size: 13px;
  }

  .remove {
    opacity: 0;
  }

  li:hover .remove,
  li:focus-within .remove {
    opacity: 1;
  }
</style>
