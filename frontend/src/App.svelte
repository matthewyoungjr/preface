<script lang="ts">
  import { tick, untrack } from "svelte";
  import { chooseFiles, onFilesDropped, onImportProgress } from "./lib/api/library";
  import { onMenuAction } from "./lib/api/menu";
  import AddBooks from "./lib/library/AddBooks.svelte";
  import FirstRun from "./lib/library/FirstRun.svelte";
  import { imports } from "./lib/library/imports.svelte";
  import { library } from "./lib/library/library.svelte";
  import Shelf from "./lib/library/Shelf.svelte";
  import Reader from "./lib/reader/Reader.svelte";
  import Settings from "./lib/settings/Settings.svelte";
  import Button from "./lib/ui/Button.svelte";
  import { settings } from "./lib/ui/settings.svelte";
  import TopBar from "./lib/ui/TopBar.svelte";

  let screen = $state<"library" | "add-books" | "reader">("library");
  let openBookId = $state("");
  // Settings covers the screen. The screen stays in place below it, on the same page.
  let showsSettings = $state(false);
  let settingsOpener: Element | null = null;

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

  function openBook(id: string) {
    openBookId = id;
    show("reader");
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
      <Reader bookId={openBookId} active={!showsSettings} onclose={goToLibrary} />
    {:else}
      {@render shell()}
    {/if}
  </div>
  {#if showsSettings}
    <Settings onclose={closeSettings} onlibrary={goToLibrary} />
  {/if}
</div>

{#snippet shell()}
  <TopBar current={screen === "library" ? "library" : undefined} onlibrary={goToLibrary} onsettings={openSettings}>
    {#if screen === "library" && library.books.length > 0}
      <Button onclick={() => show("add-books")}>Add books</Button>
    {/if}
  </TopBar>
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
    position: relative;
    height: 100vh;
  }

  .screen {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .covered {
    visibility: hidden;
  }

  main {
    flex: 1;
    overflow-y: auto;
    padding: 36px 92px 64px;
  }
</style>
