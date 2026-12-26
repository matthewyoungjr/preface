<script lang="ts">
  import { untrack } from "svelte";
  import { getNote, Layout, openLink, saveLayout, type OpenedBook, type PageBlock } from "../api/reader";
  import Icon from "../ui/Icon.svelte";
  import BookText from "./BookText.svelte";
  import { entryAt } from "./chapters";
  import Contents from "./Contents.svelte";
  import Enlarged from "./Enlarged.svelte";
  import Footer from "./Footer.svelte";
  import Footnote from "./Footnote.svelte";
  import Notice from "./Notice.svelte";
  import type { Panel } from "./panel";
  import PrintedPages from "./PrintedPages.svelte";
  import { Reading } from "./reading.svelte";
  import TextSettings from "./TextSettings.svelte";
  import Toolbar from "./Toolbar.svelte";

  let { book, onclose }: { book: OpenedBook; onclose: () => void } = $props();

  const reading = new Reading(untrack(() => book));
  const contents = $derived(book.contents ?? []);

  // Only one panel is open at a time.
  let panel = $state<Panel>();
  let layout = $state(untrack(() => book.layout));
  let notice = $state(untrack(() => book.notice));
  let enlarged = $state.raw<PageBlock>();
  let footnote = $state.raw<{ html: string; mark: HTMLElement }>();
  let toolbarFaded = $state(false);
  let toolbar: Toolbar;

  $effect(() => void reading.open());

  function turn(step: 1 | -1) {
    toolbarFaded = true;
    notice = "";
    footnote = undefined;
    void (step === 1 ? reading.next() : reading.previous());
  }

  function closePanel() {
    toolbar.focusButton(panel!);
    panel = undefined;
  }

  async function openNote(key: string, mark: HTMLElement) {
    try {
      footnote = { html: await getNote(book.id, key), mark };
    } catch (error) {
      console.error("open note", error);
    }
  }

  function closeNote() {
    footnote?.mark.focus({ preventScroll: true });
    footnote = undefined;
  }

  function changeLayout(next: string) {
    reading.clearPages();
    layout = next as Layout;
    notice = "";
    saveLayout(book.id, layout).catch((error) => console.error("save layout", error));
  }

  /** Radio buttons use the arrow keys, and an enlarged figure covers the pages. */
  function isForPages(event: KeyboardEvent) {
    const isShortcut = event.metaKey || event.ctrlKey || event.altKey;
    return !event.defaultPrevented && !isShortcut && !enlarged && !(event.target instanceof HTMLInputElement && event.key !== "Escape");
  }

  function handleKey(event: KeyboardEvent) {
    if (!isForPages(event)) {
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
      case event.key === "Escape" && footnote !== undefined:
        closeNote();
        break;
      case event.key === "Escape" && panel !== undefined:
        closePanel();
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

  /** A click beside the Aa panel or a pop-up closes it. The button of the panel also does. */
  function handlePress(event: PointerEvent) {
    const target = event.target as Element;
    if (target.closest("[role='dialog']")) {
      return;
    }
    footnote = undefined;
    if (panel === "settings" && !target.closest("header")) {
      panel = undefined;
    }
  }

  function followLink(href: string) {
    footnote = undefined;
    const inside = /^#(\d+)\.(\d+)$/.exec(href);
    if (inside) {
      void reading.goTo(Number(inside[1]), { block: Number(inside[2]), offset: 0 });
      return;
    }
    openLink(href).catch((error) => console.error("open link", error));
  }
</script>

<svelte:window onkeydown={handleKey} onpointermove={handlePointer} onpointerdown={handlePress} onresize={() => (footnote = undefined)} />

<div class="reader">
  <Toolbar
    bind:this={toolbar}
    faded={toolbarFaded && panel !== "settings"}
    open={panel}
    onfocus={() => (toolbarFaded = false)}
    ontoggle={(button) => (panel = panel === button ? undefined : button)}
    {onclose}
  />
  {#if panel === "settings"}
    <TextSettings layouts={book.layouts ?? []} {layout} hasCode={book.hasCode} onlayout={changeLayout} />
  {/if}
  <div class="middle">
    {#if panel === "contents"}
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
      {:else if layout === Layout.PrintedLayout}
        <PrintedPages {reading} sizes={book.pages ?? []} />
      {:else}
        <BookText {reading} language={book.language} onlink={followLink} onnote={openNote} onenlarge={(block) => (enlarged = block)} />
      {/if}
      {#if notice}
        <Notice text={notice} />
      {/if}
      <button type="button" class="next" aria-label="Next page" onclick={() => turn(1)}>
        <Icon name="forward" />
      </button>
    </main>
  </div>
  <Footer {reading} />
</div>
{#if footnote}
  <Footnote html={footnote.html} anchor={footnote.mark.getBoundingClientRect()} onlink={followLink} onclose={closeNote} />
{/if}
{#if enlarged}
  <Enlarged block={enlarged} onclose={() => (enlarged = undefined)} />
{/if}

<style>
  .reader {
    position: relative;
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
