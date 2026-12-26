<script lang="ts">
  import { untrack } from "svelte";
  import { getNote, Layout, openLink, saveLayout, type Highlight, type Match, type OpenedBook, type PageBlock } from "../api/reader";
  import Icon from "../ui/Icon.svelte";
  import BookText from "./BookText.svelte";
  import { entryAt } from "./chapters";
  import Contents from "./Contents.svelte";
  import Enlarged from "./Enlarged.svelte";
  import Footer from "./Footer.svelte";
  import Footnote from "./Footnote.svelte";
  import HighlightPopup from "./HighlightPopup.svelte";
  import MarkedText, { type Picked } from "./MarkedText.svelte";
  import { Marks } from "./marks.svelte";
  import Notes from "./Notes.svelte";
  import Notice from "./Notice.svelte";
  import type { Panel } from "./panel";
  import PrintedPages from "./PrintedPages.svelte";
  import { Reading } from "./reading.svelte";
  import { Search } from "./search.svelte";
  import SearchPanel from "./SearchPanel.svelte";
  import SidePanel from "./SidePanel.svelte";
  import TextSettings from "./TextSettings.svelte";
  import Toolbar from "./Toolbar.svelte";

  let { book, onclose }: { book: OpenedBook; onclose: () => void } = $props();

  const reading = new Reading(untrack(() => book));
  const marks = new Marks(untrack(() => book));
  const search = new Search(untrack(() => book.id));
  const entries = $derived(book.contents ?? []);

  // Only one panel is open at a time.
  let panel = $state<Panel>();
  let layout = $state(untrack(() => book.layout));
  let notice = $state(untrack(() => book.notice));
  let enlarged = $state.raw<PageBlock>();
  // Only one pop-up is open at a time. The focus goes back to the element that opened it.
  let footnote = $state.raw<{ html: string; anchor: DOMRect }>();
  let picked = $state.raw<Picked>();
  let opener = $state.raw<HTMLElement>();
  // The highlight that the Notes list wants to edit.
  let wanted = $state.raw<Highlight>();
  let highlightPopup = $state<HighlightPopup>();
  let pageTexts = $state(0);
  let toolbarFaded = $state(false);
  let toolbar: Toolbar;

  const highlights = $derived(marks.highlights.filter((h) => !h.missing && h.sectionId === reading.sectionId));
  const found = $derived(search.matches.filter((match) => match.sectionId === reading.sectionId));
  const wantedHere = $derived(reading.pages && wanted?.sectionId === reading.sectionId ? wanted : undefined);
  const bookmarksOnScreen = $derived(marks.bookmarks.filter((b) => reading.isOnScreen(b.sectionId, b)));

  $effect(() => void reading.open());

  function turn(step: 1 | -1) {
    toolbarFaded = true;
    notice = "";
    closePopup();
    void (step === 1 ? reading.next() : reading.previous());
  }

  function closePanel() {
    toolbar.focusButton(panel!);
    togglePanel(panel!);
  }

  function togglePanel(button: Panel) {
    if (panel === "search") {
      search.clear();
    }
    panel = panel === button ? undefined : button;
  }

  function goToMatch(match: Match) {
    search.current = match;
    goTo(match.sectionId, match.startBlock, match.startOffset);
  }

  async function openNote(key: string, mark: HTMLElement) {
    try {
      const html = await getNote(book.id, key);
      closePopup();
      footnote = { html, anchor: mark.getBoundingClientRect() };
      opener = mark;
    } catch (error) {
      console.error("open note", error);
    }
  }

  function openHighlight(next: Picked) {
    footnote = undefined;
    picked = next;
    opener = wanted && opener;
    wanted = undefined;
  }

  /** Goes to a highlight from the Notes list, and opens it there. */
  function editHighlight(highlight: Highlight) {
    closePopup();
    opener = document.activeElement as HTMLElement;
    wanted = highlight;
    goTo(highlight.sectionId, highlight.startBlock, highlight.startOffset);
  }

  /** A changed note of an existing highlight is saved. A new highlight needs a colour first. */
  function closePopup() {
    if (highlightPopup?.hasNewNote()) {
      highlightPopup.save();
    }
    footnote = picked = undefined;
  }

  function closeWithKeyboard() {
    opener?.focus({ preventScroll: true });
    getSelection()?.removeAllRanges();
    closePopup();
  }

  async function saveHighlight(color: string, note: string) {
    const { span, highlight } = picked!;
    const { sectionId } = reading;
    picked = undefined;
    opener?.focus({ preventScroll: true });
    getSelection()?.removeAllRanges();
    await tryToSave(highlight ? marks.change(highlight.id, color, note) : marks.highlight(sectionId, span, color, note));
  }

  function removeHighlight() {
    const { highlight } = picked!;
    picked = undefined;
    void tryToSave(marks.removeHighlight(highlight!.id));
  }

  function toggleBookmark() {
    const saved = bookmarksOnScreen.map((b) => marks.removeBookmark(b.id));
    void tryToSave(saved.length > 0 ? Promise.all(saved) : marks.bookmark(reading.sectionId, reading.place));
  }

  async function tryToSave(change: Promise<unknown>) {
    try {
      await change;
    } catch (error) {
      console.error("save mark", error);
      notice = "This change couldn’t be saved. Try again.";
    }
  }

  function goTo(sectionId: string, block: number, offset: number) {
    void reading.goTo(book.sections!.findIndex((section) => section.id === sectionId), { block, offset });
  }

  function changeLayout(next: string) {
    reading.clearPages();
    layout = next as Layout;
    notice = "";
    saveLayout(book.id, layout).catch((error) => console.error("save layout", error));
  }

  /** Radio buttons use the arrow keys, shift changes a selection, and an enlarged figure covers the pages. */
  function isForPages(event: KeyboardEvent) {
    const isShortcut = event.metaKey || event.ctrlKey || event.altKey || event.shiftKey;
    const isField = event.target instanceof Element && event.target.matches("input, textarea") && event.key !== "Escape";
    return !event.defaultPrevented && !isShortcut && !enlarged && !isField;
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
      case event.key === "Escape" && (footnote || picked) !== undefined:
        closeWithKeyboard();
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
    closePopup();
    if (panel === "settings" && !target.closest("header")) {
      panel = undefined;
    }
  }

  function followLink(href: string) {
    closePopup();
    const inside = /^#(\d+)\.(\d+)$/.exec(href);
    if (inside) {
      void reading.goTo(Number(inside[1]), { block: Number(inside[2]), offset: 0 });
      return;
    }
    openLink(href).catch((error) => console.error("open link", error));
  }
</script>

<svelte:window onkeydown={handleKey} onpointermove={handlePointer} onpointerdown={handlePress} onresize={closePopup} />

<div class="reader">
  <Toolbar
    bind:this={toolbar}
    faded={toolbarFaded && panel !== "settings"}
    open={panel}
    canSearch={book.canCopy}
    bookmarked={bookmarksOnScreen.length > 0}
    onfocus={() => (toolbarFaded = false)}
    ontoggle={togglePanel}
    onbookmark={toggleBookmark}
    {onclose}
  />
  {#if panel === "settings"}
    <TextSettings layouts={book.layouts ?? []} {layout} hasCode={book.hasCode} onlayout={changeLayout} />
  {/if}
  <div class="middle">
    {#if panel === "side"}
      <SidePanel>
        {#snippet contents()}
          <Contents
            {entries}
            current={entryAt(entries, reading.character)}
            onselect={(entry) => void reading.goTo(entry.section, { block: entry.block, offset: 0 })}
          />
        {/snippet}
        {#snippet notes()}
          <Notes {book} {marks} ongo={goTo} onedit={editHighlight} onremove={tryToSave} />
        {/snippet}
      </SidePanel>
    {:else if panel === "search"}
      <SearchPanel {book} {search} ongo={goToMatch} />
    {/if}
    <main>
      <button type="button" class="previous" aria-label="Previous page" onclick={() => turn(-1)}>
        <Icon name="back" />
      </button>
      {#if reading.failed}
        <p role="alert">This chapter couldn't be loaded. Go back to the library and open the book again.</p>
      {:else}
        <MarkedText
          {highlights}
          {found}
          currentMatch={search.current}
          picked={picked?.span}
          wanted={wantedHere}
          version={[reading.blocks, reading.pages, pageTexts]}
          onpick={openHighlight}
        >
          {#if layout === Layout.PrintedLayout}
            <PrintedPages {reading} sizes={book.pages ?? []} ontext={() => pageTexts++} />
          {:else}
            <BookText {reading} language={book.language} onlink={followLink} onnote={openNote} onenlarge={(block) => (enlarged = block)} />
          {/if}
        </MarkedText>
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
  <Footnote {...footnote} onlink={followLink} onclose={closeWithKeyboard} />
{/if}
{#if picked}
  <HighlightPopup
    bind:this={highlightPopup}
    anchor={picked.anchor}
    text={picked.text}
    highlight={picked.highlight}
    takesFocus={opener !== undefined}
    onsave={saveHighlight}
    onremove={removeHighlight}
  />
{/if}
{#if enlarged}
  <Enlarged block={enlarged} canCopy={book.canCopy} onclose={() => (enlarged = undefined)} />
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
