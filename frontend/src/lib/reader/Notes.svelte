<script lang="ts">
  import type { Bookmark, Highlight, OpenedBook } from "../api/reader";
  import { chapterTitle } from "./chapters";
  import type { Marks } from "./marks.svelte";
  import PlainButton from "./PlainButton.svelte";
  import { comparePlaces } from "./span";

  interface Props {
    book: OpenedBook;
    marks: Marks;
    ongo: (sectionId: string, block: number, offset: number) => void;
    onedit: (highlight: Highlight) => void;
    onremove: (action: Promise<void>) => void;
  }

  let { book, marks, ongo, onedit, onremove }: Props = $props();

  interface Item {
    id: string;
    section: number;
    block: number;
    offset: number;
    highlight?: Highlight;
    bookmark?: Bookmark;
  }

  // Highlights that are not in the book any more come last.
  const items = $derived(
    [...marks.highlights.map(highlightItem), ...marks.bookmarks.map(bookmarkItem)].sort(
      (a, b) =>
        Number(a.highlight?.missing ?? false) - Number(b.highlight?.missing ?? false) ||
        a.section - b.section ||
        comparePlaces(a.block, a.offset, b.block, b.offset),
    ),
  );

  function sectionIndex(id: string): number {
    return book.sections!.findIndex((section) => section.id === id);
  }

  function highlightItem(highlight: Highlight): Item {
    const { id, sectionId, startBlock: block, startOffset: offset } = highlight;
    return { id, section: sectionIndex(sectionId), block, offset, highlight };
  }

  function bookmarkItem(bookmark: Bookmark): Item {
    const { id, sectionId, block, offset } = bookmark;
    return { id, section: sectionIndex(sectionId), block, offset, bookmark };
  }

  function go({ section, block, offset }: Item) {
    ongo(book.sections![section].id, block, offset);
  }
</script>

{#if items.length === 0}
  <p>{book.canCopy ? "Select text to highlight it or to add a note. Bookmarks show here too." : "Your bookmarks show here."}</p>
{/if}
<ul>
  {#each items as item (item.id)}
    <li>
      {#if item.highlight}
        {@render highlightText(item, item.highlight)}
        <div class="actions">
          {#if !item.highlight.missing}
            <PlainButton onclick={() => onedit(item.highlight!)}>Edit</PlainButton>
          {/if}
          <PlainButton onclick={() => onremove(marks.removeHighlight(item.id))}>Remove</PlainButton>
        </div>
      {:else}
        <button type="button" class="bookmark" onclick={() => go(item)}>
          Bookmark: {chapterTitle(book.contents ?? [], item.section, item.block) || book.title}
          {#if book.canCopy && item.bookmark!.quote}
            <span class="note start">{item.bookmark!.quote}</span>
          {/if}
        </button>
        <div class="actions">
          <PlainButton onclick={() => onremove(marks.removeBookmark(item.id))}>Remove</PlainButton>
        </div>
      {/if}
    </li>
  {/each}
</ul>

{#snippet highlightText(item: Item, highlight: Highlight)}
  {#if highlight.missing}
    <div class="missing">
      <span class="quote">{highlight.quote}</span>
      {#if highlight.note}<span class="note">{highlight.note}</span>{/if}
      <span class="note">Not found in the book any more</span>
    </div>
  {:else}
    <button type="button" onclick={() => go(item)}>
      <span class="quote">{highlight.quote}</span>
      {#if highlight.note}<span class="note">{highlight.note}</span>{/if}
    </button>
  {/if}
{/snippet}

<style>
  p {
    padding: 8px 16px;
    color: var(--secondary-text);
    font-size: 13px;
  }

  ul {
    list-style: none;
  }

  li {
    position: relative;
    margin-bottom: 4px;
  }

  button,
  .missing {
    display: block;
    width: 100%;
    padding: 10px 16px;
    border: 0;
    border-radius: 8px;
    background: none;
    color: var(--ink);
    font: 14px/21px var(--book-font);
    text-align: left;
    overflow-wrap: anywhere;
    cursor: default;
  }

  button:hover {
    background: var(--panel);
  }

  button:focus-visible {
    outline-offset: -2px;
  }

  .bookmark {
    color: var(--accent);
    font: 13px/20px -apple-system, system-ui, sans-serif;
  }

  .quote,
  .start {
    display: -webkit-box;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 6;
    line-clamp: 6;
  }

  .start {
    -webkit-line-clamp: 1;
    line-clamp: 1;
  }

  .note {
    display: block;
    margin-top: 6px;
    color: var(--secondary-text);
    font: 13px/18px -apple-system, system-ui, sans-serif;
    white-space: pre-wrap;
  }

  .note.start {
    display: -webkit-box;
    margin-top: 2px;
  }

  /* The buttons show on hover, and when the keyboard reaches them. */
  .actions {
    display: flex;
    gap: 16px;
    height: 0;
    padding: 0 16px;
    opacity: 0;
    color: var(--secondary-text);
    font-size: 12px;
  }

  li:is(:hover, :focus-within) .actions {
    height: 24px;
    opacity: 1;
  }
</style>
