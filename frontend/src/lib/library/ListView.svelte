<script lang="ts">
  import type { BookSummary } from "../api/library";
  import Button from "../ui/Button.svelte";
  import { settings } from "../ui/settings.svelte";
  import SideList from "../ui/SideList.svelte";
  import BookMenu from "./BookMenu.svelte";
  import BookTable from "./BookTable.svelte";
  import DeleteCollection from "./DeleteCollection.svelte";
  import { library } from "./library.svelte";
  import NewCollection from "./NewCollection.svelte";
  import RenameCollection from "./RenameCollection.svelte";
  import { booksIn, groups, sortBooks } from "./shelf";

  interface Props {
    onopen: (id: string) => void;
    ondetails: (id: string) => void;
    onremove: (book: BookSummary) => void;
    oncovers: () => void;
  }

  let { onopen, ondetails, onremove, oncovers }: Props = $props();

  let menu = $state.raw<{ bookId: string; opener: HTMLElement }>();
  let dialog = $state<"rename" | "delete">();

  const collection = $derived(library.collections.find(({ id }) => id === library.group));
  const title = $derived(collection?.name ?? groups.find(({ id }) => id === library.group)?.name ?? "");
  const books = $derived(
    sortBooks(booksIn(library.books, library.group), settings.librarySort, settings.libraryDescending, library.collections),
  );
  // The menu stays open when the book leaves the group that shows.
  const menuBook = $derived(library.books.find(({ id }) => id === menu?.bookId));

  function toggleMenu(bookId: string, opener: HTMLElement) {
    menu = menu?.bookId === bookId ? undefined : { bookId, opener };
  }

  function remove(book: BookSummary) {
    menu = undefined;
    onremove(book);
  }
</script>

<div class="columns">
  <div class="side">
    <SideList label="Groups" items={[...groups, ...library.collections]} current={library.group} onselect={(id) => (library.group = id)} />
    <NewCollection />
  </div>
  <section aria-label={title}>
    <div class="top">
      <h1>{title}</h1>
      {#if collection}
        <Button onclick={() => (dialog = "rename")}>Rename</Button>
        <Button look="danger-text" onclick={() => (dialog = "delete")}>Delete</Button>
      {/if}
      <span class="view"><Button onclick={oncovers}>View as covers</Button></span>
    </div>
    {#if books.length > 0}
      <BookTable label={title} {books} menuOf={menu?.bookId} {onopen} onmenu={toggleMenu} />
    {:else}
      <p>{collection ? "This collection is empty. To add a book, open the options at the end of its row in All books." : "No books here yet."}</p>
    {/if}
  </section>
</div>
{#if menu && menuBook}
  {#key menu}
    <BookMenu
      book={menuBook}
      opener={menu.opener}
      ondetails={() => ondetails(menuBook.id)}
      onremove={() => remove(menuBook)}
      onclose={() => (menu = undefined)}
    />
  {/key}
{/if}
{#if dialog === "rename" && collection}
  <RenameCollection {collection} onclose={() => (dialog = undefined)} />
{:else if dialog === "delete" && collection}
  <DeleteCollection {collection} onclose={() => (dialog = undefined)} />
{/if}

<style>
  .columns {
    display: flex;
    align-items: flex-start;
    gap: 56px;
  }

  .side {
    position: sticky;
    top: 0;
    flex: none;
    width: 180px;
  }

  section {
    flex: 1;
    min-width: 0;
  }

  .top {
    display: flex;
    align-items: baseline;
    gap: 20px;
    margin-bottom: 14px;
  }

  h1 {
    font: 400 34px/1.3 var(--book-font);
    overflow-wrap: anywhere;
  }

  .view {
    flex: none;
    margin-left: auto;
  }

  p {
    color: var(--secondary-text);
  }

  @media (max-width: 900px) {
    .columns {
      gap: 32px;
    }

    .side {
      width: 150px;
    }
  }
</style>
