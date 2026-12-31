<script lang="ts">
  import { untrack } from "svelte";
  import { onMenuAction } from "../api/menu";
  import { exportAll, exportBook, type NotebookEntry } from "../api/notebook";
  import { keepNote } from "../api/reader";
  import HighlightPopup from "../reader/HighlightPopup.svelte";
  import Button from "../ui/Button.svelte";
  import { notSaved } from "../ui/messages";
  import SearchField from "../ui/SearchField.svelte";
  import SideList from "../ui/SideList.svelte";
  import SidePage from "../ui/SidePage.svelte";
  import Entry from "./Entry.svelte";
  import { NotebookEntries } from "./entries.svelte";

  interface Props {
    /** The book to show first. It is empty for all books. */
    bookId: string;
    onopen: (bookId: string, highlightId: string) => void;
  }

  let { bookId, onopen }: Props = $props();

  const notebook = new NotebookEntries(untrack(() => bookId));
  let problem = $state("");
  let exported = $state("");
  let isExporting = $state(false);
  let edited = $state.raw<{ entry: NotebookEntry; button: HTMLElement }>();
  let popup = $state<HighlightPopup>();

  const bookItems = $derived([
    { id: "", name: "All books" },
    ...notebook.books.map(({ id, title, removed }) => ({ id, name: title, hint: removed ? "Removed" : undefined })),
  ]);

  $effect(() => void notebook.load());
  $effect(() => onMenuAction(closePopup));

  /** A changed note is saved, as in the reader. */
  function closePopup() {
    if (popup?.hasNewNote()) {
      popup.save();
    }
    edited = undefined;
  }

  function save(color: string, note: string) {
    const { entry, button } = edited!;
    edited = undefined;
    button.focus({ preventScroll: true });
    void tryTo(notebook.change(entry.id, color, note));
  }

  function remove(entry: NotebookEntry) {
    edited = undefined;
    void tryTo(notebook.remove(entry.id));
  }

  async function tryTo(change: Promise<void>) {
    problem = "";
    try {
      await change;
    } catch (error) {
      console.error("change notebook", error);
      problem = notSaved;
    }
  }

  async function exportNotes() {
    const book = notebook.books.find(({ id }) => id === notebook.bookId);
    problem = "";
    exported = "";
    isExporting = true;
    try {
      const count = book ? Number(await exportBook(book)) : await exportAll();
      exported = exportedText(count);
    } catch (error) {
      console.error("export notes", error);
      problem = "The export didn’t finish. Choose another folder and try again.";
    }
    isExporting = false;
  }

  function exportedText(count: number): string {
    if (count === 0) {
      return "";
    }
    return count === 1 ? "Exported notes from 1 book" : `Exported notes from ${count} books`;
  }

  /** The pop-up does not move with the page. */
  function closeFromOutside(event: Event) {
    if (!(event.target instanceof Element && event.target.closest("[role='dialog']"))) {
      closePopup();
    }
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key === "Escape" && edited) {
      event.preventDefault();
      edited.button.focus({ preventScroll: true });
      edited = undefined;
    }
  }
</script>

<svelte:window onkeydown={handleKey} onpointerdown={closeFromOutside} onscrollcapture={closeFromOutside} onresize={closePopup} />

<SidePage title="Notebook">
  {#snippet side()}
    <div class="search">
      <SearchField label="Search notes" bind:value={notebook.query} onsearch={() => void notebook.load()} />
    </div>
    <SideList label="Books" items={bookItems} current={notebook.bookId} onselect={(id) => (notebook.bookId = id)} />
  {/snippet}

  {#snippet actions()}
    <span role="status">{exported}</span>
    {#if notebook.books.length > 0}
      <Button look="primary" disabled={isExporting} onclick={exportNotes}>
        {notebook.bookId ? "Export this book’s notes" : "Export all notes"}
      </Button>
    {/if}
  {/snippet}

  {#if problem}
    <p class="problem" role="alert">{problem}</p>
  {/if}
  {#if notebook.status === "failed"}
    <p role="alert">Your notes couldn’t be loaded. Quit the app and open it again.</p>
  {:else if notebook.status === "ready" && notebook.books.length === 0}
    <p>Select text in a book to highlight it or to add a note. Your highlights from all books show here.</p>
  {:else if notebook.status === "ready" && notebook.entries.length === 0}
    <p role="status">No matches</p>
  {/if}
  <ul>
    {#each notebook.entries as entry (entry.id)}
      <Entry
        {entry}
        onopen={() => onopen(entry.bookId, entry.id)}
        onedit={(button) => (edited = { entry, button })}
        onremove={() => remove(entry)}
      />
    {/each}
  </ul>
</SidePage>
{#if edited}
  <HighlightPopup
    bind:this={popup}
    anchor={edited.button.getBoundingClientRect()}
    text={(edited.entry.parts ?? []).map((part) => part.text).join("\n")}
    highlight={edited.entry}
    takesFocus
    onsave={save}
    onwrite={(color, note) => keepNote(edited!.entry.id, color, note)}
    onremove={() => remove(edited!.entry)}
  />
{/if}

<style>
  .search {
    margin-bottom: 12px;
  }

  ul {
    list-style: none;
  }

  p,
  span {
    color: var(--secondary-text);
  }

  p {
    padding: 8px 0;
  }

  .problem {
    color: var(--danger);
  }
</style>
