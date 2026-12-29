<script lang="ts">
  import { Layout } from "../api/reader";
  import PlainButton from "../ui/PlainButton.svelte";
  import { settings } from "../ui/settings.svelte";
  import { chapterAt, findChapters, minutesLeft, shareRead } from "./chapters";
  import type { Reading } from "./reading.svelte";

  let { reading }: { reading: Reading } = $props();

  const book = $derived(reading.book);
  const wayBack = $derived(reading.wayBack);
  const chapters = $derived(findChapters(book.contents ?? [], book.charCount));
  const chapter = $derived(chapterAt(chapters, reading.character));

  // The time comes from the length of the text. A book that is only page images has none.
  const hasText = $derived(book.layouts?.includes(Layout.BookLayout));

  const timeLeft = $derived.by(() => {
    if (!settings.showMinutesLeft || !hasText || !chapter || !reading.pages) {
      return "";
    }
    const isEnd = chapter.start + chapter.length <= reading.screenEnd;
    return isEnd ? "end of chapter" : `${minutesLeft(chapter, reading.character)} min left in chapter`;
  });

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
    {#if wayBack}
      <span class="back">
        <PlainButton onclick={() => void reading.goTo(wayBack.section, wayBack.place)}>Back to page</PlainButton>
      </span>
    {/if}
    <p class="numbers">
      {[pageNumbers, timeLeft].filter(Boolean).join(", ")}
    </p>
  </div>
  <div class="chapters" aria-hidden="true">
    {#each chapters as part (part.start)}
      <div class="chapter" style:flex-grow={part.length}>
        <div class="read" style:width="{shareRead(part, reading.screenEnd) * 100}%"></div>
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

  .back {
    flex: none;
    color: var(--accent);
    animation: fade-in var(--soft);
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
