<script lang="ts">
  import { untrack } from "svelte";
  import { openLink, type OpenedBook } from "../api/reader";
  import Icon from "../ui/Icon.svelte";
  import BookText from "./BookText.svelte";
  import { entryAt } from "./chapters";
  import Contents from "./Contents.svelte";
  import Footer from "./Footer.svelte";
  import PrintedPages from "./PrintedPages.svelte";
  import { Reading } from "./reading.svelte";
  import Toolbar from "./Toolbar.svelte";

  let { book, onclose }: { book: OpenedBook; onclose: () => void } = $props();

  const reading = new Reading(untrack(() => book));
  const contents = $derived(book.contents ?? []);

  let showContents = $state(false);
  let toolbarFaded = $state(false);
  let toolbar: Toolbar;

  $effect(() => void reading.open());

  function turn(step: 1 | -1) {
    toolbarFaded = true;
    void (step === 1 ? reading.next() : reading.previous());
  }

  function closeContents() {
    showContents = false;
    toolbar.focusContents();
  }

  function handleKey(event: KeyboardEvent) {
    if (event.defaultPrevented || event.metaKey || event.ctrlKey || event.altKey) {
      return;
    }
    // Space already presses a focused button.
    const isPressing = event.target instanceof Element && event.target.closest("button, a");
    switch (true) {
      case event.key === "ArrowRight" || (event.key === " " && !isPressing):
        turn(1);
        break;
      case event.key === "ArrowLeft":
        turn(-1);
        break;
      case event.key === "Escape" && showContents:
        closeContents();
        break;
      default:
        return;
    }
    event.preventDefault();
  }

  /** The hand on the mouse always shakes a little when it clicks to turn a page. */
  function handlePointer(event: PointerEvent) {
    if (Math.hypot(event.movementX, event.movementY) > 3) {
      toolbarFaded = false;
    }
  }

  function followLink(href: string) {
    const inside = /^#(\d+)\.(\d+)$/.exec(href);
    if (inside) {
      void reading.goTo(Number(inside[1]), { block: Number(inside[2]), offset: 0 });
      return;
    }
    openLink(href).catch((error) => console.error("open link", error));
  }
</script>

<svelte:window onkeydown={handleKey} onpointermove={handlePointer} />

<div class="reader">
  <Toolbar
    bind:this={toolbar}
    faded={toolbarFaded}
    contentsOpen={showContents}
    onfocus={() => (toolbarFaded = false)}
    oncontents={() => (showContents = !showContents)}
    {onclose}
  />
  <div class="middle">
    {#if showContents}
      <Contents
        entries={contents}
        current={entryAt(contents, reading.character)}
        onselect={(entry) => void reading.goTo(entry.section, { block: entry.block, offset: 0 })}
      />
    {/if}
    <main>
      <button type="button" class="previous" aria-label="Previous page" onclick={() => turn(-1)}>
        <Icon name="back" />
      </button>
      {#if reading.failed}
        <p role="alert">This chapter couldn't be loaded. Go back to the library and open the book again.</p>
      {:else if book.pages?.length}
        <PrintedPages {reading} sizes={book.pages} />
      {:else}
        <BookText {reading} language={book.language} onlink={followLink} />
      {/if}
      <button type="button" class="next" aria-label="Next page" onclick={() => turn(1)}>
        <Icon name="forward" />
      </button>
    </main>
  </div>
  <Footer {reading} />
</div>

<style>
  .reader {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .middle {
    display: flex;
    flex: 1;
    min-height: 0;
  }

  main {
    position: relative;
    flex: 1;
    min-width: 0;
    padding: 20px 80px;
  }

  main > button {
    position: absolute;
    top: 50%;
    display: flex;
    margin-top: -40px;
    padding: 12px;
    border: 0;
    border-radius: 8px;
    background: none;
    color: var(--secondary-text);
    cursor: default;
  }

  main > button:hover {
    color: var(--ink);
  }

  .previous {
    left: 16px;
  }

  .next {
    right: 16px;
  }
</style>
