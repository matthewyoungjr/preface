<script lang="ts">
  import type { BookSummary } from "../api/library";
  import Icon from "../ui/Icon.svelte";
  import { changeSettings, settings } from "../ui/settings.svelte";
  import { library } from "./library.svelte";
  import { collectionText, dayText, progressText } from "./shelf";

  interface Props {
    label: string;
    books: BookSummary[];
    /** The book with an open menu. */
    menuOf: string | undefined;
    onopen: (id: string) => void;
    onmenu: (id: string, button: HTMLElement) => void;
  }

  let { label, books, menuOf, onopen, onmenu }: Props = $props();

  const columns = { title: "Title", author: "Author", collection: "Collection", progress: "Progress", lastRead: "Last read" };
  // The first click on one of these shows the highest value on top.
  const startsHigh = ["progress", "lastRead"];

  const now = new Date();
  const direction = $derived(settings.libraryDescending ? "descending" : "ascending");

  function sort(column: string) {
    const isSame = column === settings.librarySort;
    changeSettings({
      librarySort: column,
      libraryDescending: isSame ? !settings.libraryDescending : startsHigh.includes(column),
    });
  }
</script>

<table aria-label={label}>
  <thead>
    <tr>
      {#each Object.entries(columns) as [column, name] (column)}
        <th class={column} aria-sort={column === settings.librarySort ? direction : undefined}>
          <button type="button" onclick={() => sort(column)}>
            {name}{#if column === settings.librarySort}<span aria-hidden="true">{settings.libraryDescending ? " ↓" : " ↑"}</span>{/if}
          </button>
        </th>
      {/each}
      <th class="more"><span class="visually-hidden">Options</span></th>
    </tr>
  </thead>
  <tbody>
    {#each books as book (book.id)}
      <tr>
        <td><button type="button" class="open" title={book.title} onclick={() => onopen(book.id)}>{book.title}</button></td>
        <td title={book.author}>{book.author}</td>
        <td class="collection" title={collectionText(book, library.collections)}>{collectionText(book, library.collections)}</td>
        <td>{progressText(book)}</td>
        <td>{dayText(book.openedAt, now)}</td>
        <td class="more">
          <button
            type="button"
            aria-label="Options for {book.title}"
            aria-haspopup="dialog"
            aria-expanded={book.id === menuOf}
            onclick={(event) => onmenu(book.id, event.currentTarget)}
          >
            <Icon name="more" />
          </button>
        </td>
      </tr>
    {/each}
  </tbody>
</table>

<style>
  table {
    width: 100%;
    border-collapse: collapse;
    font-size: 13px;
    table-layout: fixed;
  }

  .author {
    width: 25%;
  }

  .collection {
    width: 17%;
  }

  .progress {
    width: 96px;
  }

  .lastRead {
    width: 96px;
  }

  .more {
    width: 36px;
    padding-right: 0;
    text-align: right;
  }

  th {
    padding: 6px 12px 10px 0;
    border-bottom: 1px solid var(--secondary-text);
    font-weight: 500;
    text-align: left;
  }

  td {
    overflow: hidden;
    height: 53px;
    padding: 0 12px 0 0;
    border-bottom: 1px solid var(--line);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  button {
    padding: 2px 0;
    border: 0;
    border-radius: 4px;
    background: none;
    color: var(--secondary-text);
    font: inherit;
    cursor: default;
  }

  button:hover,
  th[aria-sort] button {
    color: var(--ink);
  }

  .open {
    overflow: hidden;
    max-width: 100%;
    color: var(--ink);
    font: 17px/28px var(--book-font);
    text-overflow: ellipsis;
    white-space: nowrap;
    vertical-align: middle;
  }

  .open:hover {
    color: var(--accent);
  }

  .open:focus-visible {
    outline-offset: -2px;
  }

  .more button {
    display: inline-flex;
    padding: 8px;
  }

  @media (max-width: 900px) {
    .collection {
      display: none;
    }
  }
</style>
