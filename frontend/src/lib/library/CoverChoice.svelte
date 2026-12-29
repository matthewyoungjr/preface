<script lang="ts">
  import type { BookSummary } from "../api/library";
  import Button from "../ui/Button.svelte";
  import BookCover from "./BookCover.svelte";

  interface Props {
    book: BookSummary;
    /** True when the reader chose the cover. */
    isOwn: boolean;
    onchoose: () => void;
    onreset: () => void;
  }

  let { book, isOwn, onchoose, onreset }: Props = $props();
</script>

<div class="cover">
  <BookCover {book} />
  <div class="actions">
    <Button onclick={onchoose}>Change cover</Button>
    {#if isOwn}
      <Button onclick={onreset}>Use original cover</Button>
    {/if}
  </div>
</div>

<style>
  .cover {
    flex: none;
    width: 260px;
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 20px;
    margin-top: 20px;
  }

  @media (max-width: 900px) {
    .cover {
      width: 160px;
    }
  }
</style>
