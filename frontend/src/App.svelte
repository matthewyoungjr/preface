<script lang="ts">
  import { tick, untrack } from "svelte";
  import { chooseFiles, onFilesDropped, onImportProgress } from "./lib/api/library";
  import { onMenuAction } from "./lib/api/menu";
  import AddBooks from "./lib/library/AddBooks.svelte";
  import BookDetails from "./lib/library/BookDetails.svelte";
  import FirstRun from "./lib/library/FirstRun.svelte";
  import { imports } from "./lib/library/imports.svelte";
  import { library } from "./lib/library/library.svelte";
  import RepairStatus from "./lib/library/RepairStatus.svelte";
  import Shelf from "./lib/library/Shelf.svelte";
  import Notebook from "./lib/notebook/Notebook.svelte";
  import Reader from "./lib/reader/Reader.svelte";
  import Settings from "./lib/settings/Settings.svelte";
  import Button from "./lib/ui/Button.svelte";
  import { settings } from "./lib/ui/settings.svelte";
  import TopBar from "./lib/ui/TopBar.svelte";

  let screen = $state<"library" | "add-books" | "details" | "notebook" | "reader">("library");
  let openBookId = $state("");
  let detailsId = $state("");
  let notebookBookId = $state("");
  let openHighlightId = $state<string>();
  // Settings covers the screen. The screen stays in place below it, on the same page.
  let showsSettings = $state(false);
  let settingsOpener: Element | null = null;

  // The part of the top bar that each screen belongs to.
  const tabs = { library: "library", details: "library", notebook: "notebook", "add-books": undefined, reader: undefined } as const;

  const menuActions: Record<string, () => void> = {
    "add-books": () => void choose(),
    "open-settings": openSettings,
  };

  function show(next: typeof screen) {
    screen = next;
    showsSettings = false;
  }

  function addFiles(paths: string[]) {
    if (paths.length === 0) {
      return;
    }
    show("add-books");
    imports.add(paths);
  }

  function openBook(id: string, highlightId?: string) {
    openBookId = id;
    openHighlightId = highlightId;
    show("reader");
  }

  function showDetails(id: string) {
    detailsId = id;
    show("details");
  }

  function showNotebook(bookId = "") {
    notebookBookId = bookId;
    show("notebook");
  }

  function goToLibrary() {
    show("library");
    void library.load();
  }

  async function choose() {
    addFiles(await chooseFiles());
  }

  function openSettings() {
    if (showsSettings) {
      return;
    }
    // An open dialog would lie on top of Settings.
    document.querySelectorAll("dialog").forEach((dialog) => dialog.close());
    settingsOpener = document.activeElement;
    showsSettings = true;
  }

  async function closeSettings() {
    showsSettings = false;
    await tick();
    if (settingsOpener instanceof HTMLElement) {
      settingsOpener.focus({ preventScroll: true });
    }
  }

  async function start() {
    await library.load();
    const last = library.books[0];
    if (settings.openLastBook && last?.started && screen === "library") {
      openBook(last.id);
    }
  }

  $effect(() => {
    void untrack(start);
    const stopListening = [
      onFilesDropped(addFiles),
      onMenuAction((action) => menuActions[action]?.()),
      onImportProgress((progress) => imports.showProgress(progress)),
    ];
    return () => stopListening.forEach((stop) => stop());
  });
</script>

<div class="window" data-file-drop-target>
  <div class={["screen", { covered: showsSettings }]}>
    {#if screen === "reader"}
      <Reader
        bookId={openBookId}
        highlightId={openHighlightId}
        active={!showsSettings}
        onclose={goToLibrary}
        onopen={(id) => openBook(id)}
        onnotebook={showNotebook}
        onsettings={openSettings}
      />
    {:else}
      {@render shell()}
    {/if}
  </div>
  {#if showsSettings}
    <Settings onclose={closeSettings} onlibrary={goToLibrary} onnotebook={() => showNotebook()} />
  {/if}
</div>

{#snippet shell()}
  <TopBar
    current={tabs[screen]}
    onlibrary={goToLibrary}
    onnotebook={() => showNotebook()}
    onsettings={openSettings}
  >
    {#if screen === "library" && library.books.length > 0}
      <Button onclick={() => show("add-books")}>Add books</Button>
    {/if}
  </TopBar>
  {#if screen === "notebook"}
    <Notebook bookId={notebookBookId} onopen={openBook} />
  {:else}
    {@render libraryPage()}
  {/if}
  <RepairStatus active={!showsSettings} />
{/snippet}

{#snippet libraryPage()}
  <main>
    {#if screen === "add-books"}
      <div class="page"><AddBooks onchoose={choose} onopen={openBook} /></div>
    {:else if library.status === "failed"}
      <p role="alert">Your library couldn't be opened. Quit the app and open it again.</p>
    {:else if screen === "details"}
      <div class="page"><BookDetails id={detailsId} active={!showsSettings} onopen={openBook} onclose={goToLibrary} /></div>
    {:else if library.books.length > 0}
      <div class="page"><Shelf onopen={openBook} ondetails={showDetails} /></div>
    {:else if library.status === "ready"}
      <div class="page"><FirstRun onchoose={choose} /></div>
    {/if}
  </main>
{/snippet}

<style>
  .window {
    position: relative;
    height: 100vh;
  }

  .screen {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .page {
    animation: fade-in var(--soft);
  }

  .covered {
    visibility: hidden;
  }

  main {
    flex: 1;
    overflow-y: auto;
    padding: 36px 92px 64px;
  }

  @media (max-width: 900px) {
    main {
      padding: 28px 32px 48px;
    }
  }
</style>
