<script lang="ts">
  import type { BookSummary } from "../api/library";
  import Button from "../ui/Button.svelte";
  import BookCover from "./BookCover.svelte";
  import { progressText } from "./shelf";

  interface Props {
    label: string;
    books: BookSummary[];
    onopen: (book: BookSummary) => void;
    onremove: (book: BookSummary) => void;
  }

  let { label, books, onopen, onremove }: Props = $props();
</script>

<ul aria-label={label}>
  {#each books as book (book.id)}
    <li>
      <button type="button" class="open" aria-label="Open {book.title}" onclick={() => onopen(book)}><BookCover {book} /></button>
      <p class="author">{book.author}</p>
      <div class="status">
        <span>{progressText(book)}</span>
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

  .open {
    display: block;
    width: 100%;
    padding: 0;
    border: 0;
    background: none;
    text-align: left;
    cursor: default;
  }

  .open:hover {
    transform: translateY(-3px);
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
    transition: opacity var(--quick);
  }

  li:hover .remove,
  li:focus-within .remove {
    opacity: 1;
  }
</style>
