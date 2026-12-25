<script lang="ts">
  import { chapterAt, findChapters, minutesLeft, shareRead } from "./chapters";
  import type { Reading } from "./reading.svelte";

  let { reading }: { reading: Reading } = $props();

  const book = $derived(reading.book);
  const chapters = $derived(findChapters(book.contents ?? [], book.charCount));
  const chapter = $derived(chapterAt(chapters, reading.character));

  // The time comes from the length of the text, and page images have none.
  const minutes = $derived(chapter && !book.pages?.length ? minutesLeft(chapter, reading.character) : undefined);

  const pageNumbers = $derived.by(() => {
    if (!reading.pages) {
      return "";
    }
    const { count, visible } = reading.pages;
    const first = reading.page + 1;
    const last = Math.min(first + visible - 1, count);
    return first === last ? `Page ${first} of ${count}` : `Pages ${first}–${last} of ${count}`;
  });
</script>

<footer>
  <div class="text">
    <p>{[book.title, book.author].filter(Boolean).join(", ")}</p>
    <p class="numbers">
      {pageNumbers}{#if pageNumbers && minutes}, {minutes} min left in chapter{/if}
    </p>
  </div>
  <div class="chapters" aria-hidden="true">
    {#each chapters as part (part.start)}
      <div class="chapter" style:flex-grow={part.length}>
        <div class="read" style:width="{shareRead(part, reading.character) * 100}%"></div>
      </div>
    {/each}
  </div>
</footer>

<style>
  footer {
    flex: none;
    padding: 6px 32px 20px;
    color: var(--secondary-text);
    font-size: 13px;
  }

  .text {
    display: flex;
    justify-content: space-between;
    gap: 32px;
  }

  p {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .numbers {
    flex: none;
    font-variant-numeric: tabular-nums;
  }

  .chapters {
    display: flex;
    gap: 2px;
    overflow: hidden;
    margin-top: 10px;
  }

  .chapter {
    flex-basis: 0;
    height: 3px;
    border-radius: 1px;
    background: var(--line);
  }

  .read {
    height: 100%;
    border-radius: 1px;
    background: var(--accent);
  }
</style>
