<script lang="ts">
  import { chooseFiles, onFilesDropped, onImportProgress } from "./lib/api/library";
  import { onMenuAction } from "./lib/api/menu";
  import AddBooks from "./lib/library/AddBooks.svelte";
  import FirstRun from "./lib/library/FirstRun.svelte";
  import { imports } from "./lib/library/imports.svelte";
  import { library } from "./lib/library/library.svelte";
  import Shelf from "./lib/library/Shelf.svelte";
  import Reader from "./lib/reader/Reader.svelte";
  import Button from "./lib/ui/Button.svelte";

  let screen = $state<"library" | "add-books" | "reader">("library");
  let openBookId = $state("");

  function addFiles(paths: string[]) {
    if (paths.length === 0) {
      return;
    }
    screen = "add-books";
    imports.add(paths);
  }

  function openBook(id: string) {
    openBookId = id;
    screen = "reader";
  }

  function closeBook() {
    screen = "library";
    void library.load();
  }

  async function choose() {
    addFiles(await chooseFiles());
  }

  $effect(() => {
    void library.load();
    const stopListening = [
      onFilesDropped(addFiles),
      onMenuAction((action) => action === "add-books" && void choose()),
      onImportProgress((progress) => imports.showProgress(progress)),
    ];
    return () => stopListening.forEach((stop) => stop());
  });
</script>

<div class="window" data-file-drop-target>
  {#if screen === "reader"}
    <Reader bookId={openBookId} onclose={closeBook} />
  {:else}
    {@render shell()}
  {/if}
</div>

{#snippet shell()}
  <header>
    <nav>
      <button type="button" aria-current={screen === "library" ? "page" : undefined} onclick={() => (screen = "library")}>
        Library
      </button>
    </nav>
    {#if screen === "library" && library.books.length > 0}
      <Button onclick={() => (screen = "add-books")}>Add books</Button>
    {/if}
  </header>
  <main>
    {#if screen === "add-books"}
      <AddBooks onchoose={choose} onopen={openBook} />
    {:else if library.status === "failed"}
      <p role="alert">Your library couldn't be opened. Quit the app and open it again.</p>
    {:else if library.books.length > 0}
      <Shelf books={library.books} onopen={openBook} />
    {:else if library.status === "ready"}
      <FirstRun onchoose={choose} />
    {/if}
  </main>
{/snippet}

<style>
  .window {
    display: flex;
    flex-direction: column;
    height: 100vh;
  }

  header {
    --wails-draggable: drag;
    display: flex;
    flex: none;
    align-items: center;
    justify-content: space-between;
    height: 56px;
    padding: 0 32px 0 calc(var(--window-buttons) + 6px);
  }

  header :global(button) {
    --wails-draggable: no-drag;
  }

  nav button {
    padding: 4px 0;
    border: 0;
    border-radius: 4px;
    background: none;
    color: var(--secondary-text);
    font: inherit;
    font-size: 13px;
    font-weight: 500;
    cursor: default;
  }

  nav button[aria-current] {
    color: var(--ink);
  }

  main {
    flex: 1;
    overflow-y: auto;
    padding: 36px 92px 64px;
  }
</style>
