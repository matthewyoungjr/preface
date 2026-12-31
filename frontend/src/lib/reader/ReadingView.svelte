<script lang="ts">
  import { tick, untrack } from "svelte";
  import { finishBook, getBlocks, getNote, keepNote, Layout, openLink, saveLayout, takeFinishing } from "../api/reader";
  import type { Highlight, Match, OpenedBook, PageBlock } from "../api/reader";
  import { onMenuAction, showBookMenu } from "../api/menu";
  import Icon from "../ui/Icon.svelte";
  import { isLargerWithoutShift } from "../ui/macos";
  import { notSaved } from "../ui/messages";
  import { changeTextSize, settings } from "../ui/settings.svelte";
  import BookText from "./BookText.svelte";
  import { entryAt, sectionIndex } from "./chapters";
  import Contents from "./Contents.svelte";
  import Enlarged from "./Enlarged.svelte";
  import Finished from "./Finished.svelte";
  import Footer from "./Footer.svelte";
  import Footnote from "./Footnote.svelte";
  import HighlightPopup from "./HighlightPopup.svelte";
  import LanguageMenu from "./LanguageMenu.svelte";
  import Links from "./Links.svelte";
  import MarkedText, { type Picked } from "./MarkedText.svelte";
  import { Marks } from "./marks.svelte";
  import Notes from "./Notes.svelte";
  import Notice from "./Notice.svelte";
  import PinnedListing from "./PinnedListing.svelte";
  import PrintedPages from "./PrintedPages.svelte";
  import { Reading } from "./reading.svelte";
  import { Ruler } from "./ruler.svelte";
  import { Search } from "./search.svelte";
  import SearchPanel from "./SearchPanel.svelte";
  import SidePanel from "./SidePanel.svelte";
  import TextSettings from "./TextSettings.svelte";
  import Toolbar, { type Panel } from "./Toolbar.svelte";

  interface Props {
    book: OpenedBook;
    highlightId?: string;
    active: boolean;
    onclose: () => void;
    onopen: (bookId: string) => void;
    onnotebook: (bookId?: string) => void;
    onsettings: () => void;
  }

  let { book, highlightId, active, onclose, onopen, onnotebook, onsettings }: Props = $props();

  // Beside a panel, the text of a narrower page gets too thin.
  const panelBelow = 900;

  const reading = new Reading(untrack(() => book));
  const ruler = new Ruler(reading);
  const marks = new Marks(untrack(() => book));
  const search = new Search(untrack(() => book.id));
  const entries = $derived(book.contents ?? []);

  // Only one panel is open at a time.
  let panel = $state<Panel>();
  let layout = $state(untrack(() => book.layout));
  let notice = $state(untrack(() => book.notice));
  let enlarged = $state.raw<PageBlock>();
  let pinned = $state.raw<{ sectionId: string; block: PageBlock }>();
  /** The width of the page and the pinned listing together. */
  let width = $state(0);
  // Only one pop-up is open at a time. The focus goes back to the element that opened it.
  let footnote = $state.raw<{ html: string; anchor: DOMRect }>();
  let languageMenu = $state.raw<{ sectionId: string; block: number }>();
  let picked = $state.raw<Picked>();
  let opener = $state.raw<HTMLElement>();
  // The highlight that the Notes list wants to edit.
  let wanted = $state.raw<Highlight>();
  let highlightPopup = $state<HighlightPopup>();
  let pageTexts = $state(0);
  let toolbarFaded = $state(false);
  // The Finishing screen covers the page, as Settings does.
  let finished = $state(false);
  let focusedOnPage: Element | null = null;
  let toolbar: Toolbar;
  let searchPanel = $state<SearchPanel>();

  // WebKit paints the highlight colours also on a dialog that covers the page.
  const isReading = $derived(active && !finished);
  const isCovered = $derived(enlarged !== undefined || !isReading);
  const highlights = $derived(isCovered ? [] : marks.highlights.filter((h) => !h.missing && h.sectionId === reading.sectionId));
  const found = $derived(isCovered ? [] : search.matches.filter((match) => match.sectionId === reading.sectionId));
  const wantedHere = $derived(reading.pages && wanted?.sectionId === reading.sectionId ? wanted : undefined);
  const pinnedHere = $derived(pinned?.sectionId === reading.sectionId ? pinned.block.number : undefined);
  const bookmarksOnScreen = $derived(marks.bookmarks.filter((b) => reading.isOnScreen(b.sectionId, b)));

  // The menu in Go has the same names.
  const menuActions: Record<string, () => void> = {
    next: () => void turn(1),
    previous: () => void turn(-1),
    side: () => pressPanel("side"),
    search: () => (searchPanel ? searchPanel.focus() : pressPanel("search")),
    settings: () => pressPanel("settings"),
    bookmark: toggleBookmark,
    larger: () => changeTextSize(1),
    smaller: () => changeTextSize(-1),
    library: leave,
    "add-books": closePopup,
    "open-settings": closePopup,
  };

  $effect(() => untrack(open));

  $effect(() =>
    onMenuAction((action) => {
      enlarged = undefined;
      menuActions[action]?.();
    }),
  );

  $effect(() =>
    showBookMenu({
      isOpen: isReading,
      canSearch: isReading && book.canCopy,
      canResize: isReading && layout === Layout.BookLayout,
    }),
  );
  $effect(() => () => showBookMenu({ isOpen: false, canSearch: false, canResize: false }));

  function open() {
    const highlight = marks.highlights.find((h) => h.id === highlightId && !h.missing);
    if (highlightId && !highlight) {
      notice = "This highlight is not in the book any more.";
    }
    void reading.open(highlight);
  }

  /** The ruler starts at the first lines of the new pages, or at the last ones when rulerStep is -1. */
  async function turn(step: 1 | -1, rulerStep: 1 | -1 = 1) {
    toolbarFaded = settings.hideControls;
    notice = "";
    closePopup();
    if (step === 1 && reading.isOver) {
      await finish();
      return;
    }
    const { section, page } = reading;
    await (step === 1 ? reading.next() : reading.previous());
    if (section !== reading.section || page !== reading.page) {
      ruler.start(rulerStep);
    }
  }

  async function finish() {
    try {
      // A short last chapter can be over without a page turn.
      await finishBook(book.id);
      // The second of two quick presses gets false.
      if (await takeFinishing(book.id)) {
        focusedOnPage = document.activeElement;
        finished = true;
      }
    } catch (error) {
      console.error("show finishing screen", error);
    }
  }

  async function goBackToPage() {
    finished = false;
    await tick();
    if (focusedOnPage instanceof HTMLElement) {
      focusedOnPage.focus({ preventScroll: true });
    }
  }

  /** The up and down keys scroll a panel, so there they do not move the ruler. */
  function moveRuler(step: 1 | -1, target: Element): boolean {
    if (!ruler.clear || target.closest("aside, [role='dialog']")) {
      return false;
    }
    if (!ruler.move(step)) {
      void turn(step, step);
    }
    return true;
  }

  /** The keyboard opens a panel, and closes it again. */
  function pressPanel(button: Panel) {
    closePopup();
    if (panel === button) {
      closePanel();
    } else {
      togglePanel(button);
    }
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

  /** A second press on the label closes the menu. */
  function toggleLanguageMenu(block: PageBlock, label: HTMLElement) {
    const isOpen = languageMenu !== undefined && opener === label;
    closePopup();
    opener = label;
    languageMenu = isOpen ? undefined : { sectionId: reading.sectionId, block: block.number };
  }

  /** The pinned listing can be in another chapter, and it shows the new colours too. */
  async function showNewLanguages() {
    await reading.reload();
    if (pinned) {
      const { sectionId, block } = pinned;
      const blocks = await getBlocks(sectionId);
      pinned = { sectionId, block: blocks.find(({ number }) => number === block.number) ?? block };
    }
  }

  function openHighlight(next: Picked) {
    footnote = languageMenu = undefined;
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

  /** A changed or a new note is saved. */
  function closePopup() {
    if (picked && highlightPopup?.hasNewNote()) {
      highlightPopup.save();
    }
    footnote = picked = languageMenu = undefined;
  }

  function closeWithKeyboard() {
    opener?.focus({ preventScroll: true });
    getSelection()?.removeAllRanges();
    if (picked && !picked.highlight) {
      // Escape drops a new note.
      keepUnfinished(settings.highlightColor, "");
      picked = undefined;
      return;
    }
    closePopup();
  }

  /** Without this, quitting the app loses the note that the reader writes. */
  function keepUnfinished(color: string, note: string) {
    const { span, highlight } = picked!;
    if (highlight) {
      keepNote(highlight.id, color, note);
    } else {
      marks.keepNew(reading.sectionId, span, color, note);
    }
  }

  function leave() {
    closePopup();
    onclose();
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
      notice = notSaved;
    }
  }

  function goTo(sectionId: string, block: number, offset: number) {
    void reading.goTo(sectionIndex(book, sectionId), { block, offset });
  }

  function togglePin(block: PageBlock) {
    pinned = block.number === pinnedHere ? undefined : { sectionId: reading.sectionId, block };
  }

  function showPinned() {
    const { sectionId, block } = pinned!;
    void reading.visit(sectionIndex(book, sectionId), { block: block.number, offset: 0 });
  }

  function changeLayout(next: string) {
    reading.clearPages();
    layout = next as Layout;
    if (layout === Layout.PrintedLayout) {
      pinned = undefined;
    }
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
    if (!isReading) {
      return;
    }
    if (isLargerWithoutShift(event) && layout === Layout.BookLayout) {
      event.preventDefault();
      changeTextSize(1);
    }
    if (isForPages(event) && pressKey(event.key, event.target instanceof Element ? event.target : document.body)) {
      event.preventDefault();
    }
  }

  /** Returns false for a key that has nothing to do. */
  function pressKey(key: string, target: Element): boolean {
    switch (key) {
      case "ArrowRight":
        void turn(1);
        return true;
      case "ArrowLeft":
        void turn(-1);
        return true;
      case " ":
        // Space already presses a focused button.
        if (target.closest("button, a")) {
          return false;
        }
        void turn(1);
        return true;
      case "ArrowDown":
        return moveRuler(1, target);
      case "ArrowUp":
        return moveRuler(-1, target);
      case "Escape":
        return closeTopmost();
    }
    return false;
  }

  function closeTopmost(): boolean {
    if (footnote || picked || languageMenu) {
      closeWithKeyboard();
      return true;
    }
    if (panel) {
      closePanel();
      return true;
    }
    return false;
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
    if (!isReading || target.closest("[role='dialog']") || (languageMenu && opener?.contains(target))) {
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

<div class={["reader", { covered: finished }]}>
  <Toolbar
    bind:this={toolbar}
    faded={toolbarFaded && panel !== "settings"}
    open={panel}
    canSearch={book.canCopy}
    bookmarked={bookmarksOnScreen.length > 0}
    onfocus={() => (toolbarFaded = false)}
    ontoggle={togglePanel}
    onbookmark={toggleBookmark}
    onclose={leave}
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
      <SearchPanel bind:this={searchPanel} {book} {search} ongo={goToMatch} />
    {/if}
    <div class={["pages", { stacked: width < panelBelow }]} bind:clientWidth={width}>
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
              <BookText
                {reading}
                {ruler}
                language={book.language}
                wantedPages={pinned ? 1 : settings.pages}
                pinned={pinnedHere}
                onlink={followLink}
                onnote={openNote}
                onlanguage={toggleLanguageMenu}
                onpin={togglePin}
                onenlarge={(block) => (enlarged = block)}
              />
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
      {#if pinned}
        {#key `${pinned.sectionId}.${pinned.block.number}`}
          <Links onlink={followLink} onnote={openNote}>
            <PinnedListing
              block={pinned.block}
              canCopy={book.canCopy}
              below={width < panelBelow}
              onshow={showPinned}
              onunpin={() => (pinned = undefined)}
            />
          </Links>
        {/key}
      {/if}
    </div>
  </div>
  <Footer {reading} />
</div>
{#if footnote}
  <Footnote {...footnote} onlink={followLink} onclose={closeWithKeyboard} />
{/if}
{#if languageMenu}
  <!-- Each listing gets a new menu, so the choice always starts with "This listing". -->
  {#key languageMenu}
    <LanguageMenu bookId={book.id} {...languageMenu} opener={opener!} onchange={showNewLanguages} onclose={closeWithKeyboard} />
  {/key}
{/if}
{#if picked}
  <HighlightPopup
    bind:this={highlightPopup}
    anchor={picked.anchor}
    text={picked.text}
    highlight={picked.highlight}
    takesFocus={opener !== undefined}
    onsave={saveHighlight}
    onwrite={keepUnfinished}
    onremove={removeHighlight}
  />
{/if}
{#if enlarged}
  <Enlarged block={enlarged} canCopy={book.canCopy} onclose={() => (enlarged = undefined)} />
{/if}
{#if finished}
  <Finished
    bookId={book.id}
    highlightCount={marks.highlights.length}
    {active}
    onback={goBackToPage}
    {onopen}
    onlibrary={onclose}
    {onnotebook}
    {onsettings}
  />
{/if}

<style>
  .reader {
    position: relative;
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .covered {
    visibility: hidden;
  }

  .middle {
    display: flex;
    flex: 1;
    min-height: 0;
  }

  .pages {
    display: flex;
    flex: 1;
    min-width: 0;
  }

  .stacked {
    flex-direction: column;
  }

  main {
    position: relative;
    flex: 1;
    min-width: 0;
    min-height: 0;
    padding: 20px 80px;
  }

  main > button {
    position: absolute;
    top: 50%;
    display: flex;
    margin-top: -40px;
    padding: 12px;
    border-radius: 8px;
    color: var(--secondary-text);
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
