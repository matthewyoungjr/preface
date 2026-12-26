<script lang="ts">
  import type { Snippet } from "svelte";
  import { copyText, type Highlight, type Match } from "../api/reader";
  import { colors } from "./marks.svelte";
  import { contains, isSameSpan, placeAt, rangesOf, spanOf, textOf, type Span } from "./span";

  export interface Picked {
    span: Span;
    anchor: DOMRect;
    text: string;
    /** The highlight that is already there. */
    highlight?: Highlight;
  }

  interface Props {
    /** The highlights of the current section. */
    highlights: Highlight[];
    /** The matches of the search in the current section. */
    found: Match[];
    currentMatch: Match | undefined;
    picked: Span | undefined;
    /** The Notes list asks for this highlight. It opens when its text is on screen. */
    wanted: Highlight | undefined;
    /** This changes when the page shows new text. */
    version: unknown;
    onpick: (picked: Picked) => void;
    children: Snippet;
  }

  let { highlights, found, currentMatch, picked, wanted, version, onpick, children }: Props = $props();
  // These lie on the marks of the reader, the last one on top.
  const topmost = ["found", "found-current", "picked"];

  let root: HTMLElement;
  let isSelecting = false;

  $effect(() => {
    void version;
    for (const color of colors) {
      paint(`mark-${color}`, highlights.filter((h) => h.color === color && h !== picked));
    }
  });

  $effect(() => {
    void version;
    paint("found", found.filter((match) => match !== currentMatch));
    paint("found-current", found.filter((match) => match === currentMatch));
  });

  $effect(() => {
    void version;
    paint("picked", picked ? [picked] : []);
  });

  $effect(() => {
    void version;
    if (wanted) {
      pick(wanted, wanted.quote, wanted);
    }
  });

  // The names belong to the whole window, so nothing may stay when the book closes.
  $effect(() => () => CSS.highlights.clear());

  /** theme.css has the colour of each name. */
  function paint(name: string, spans: Span[]) {
    // WebKit does not draw a highlight that replaces one with the same name.
    CSS.highlights.delete(name);
    const highlight = new globalThis.Highlight(...spans.flatMap((span) => rangesOf(root, span)));
    highlight.priority = topmost.indexOf(name) + 1;
    CSS.highlights.set(name, highlight);
  }

  function selected(): Range | undefined {
    const selection = getSelection();
    const isHere = selection?.rangeCount && !selection.isCollapsed && root.contains(selection.anchorNode);
    return isHere ? selection.getRangeAt(0) : undefined;
  }

  /** A selection stays when the reader presses a button, and must not open again. */
  function endSelection() {
    if (isSelecting) {
      isSelecting = false;
      setTimeout(pickSelection);
    }
  }

  function pickSelection() {
    const range = selected();
    const span = range && spanOf(root, range);
    const text = span ? textOf(root, span) : "";
    if (range && span && text.trim()) {
      const same = highlights.find((h) => isSameSpan(h, span));
      pick(same ?? span, text, same);
    }
  }

  function pick(span: Span, text: string, highlight?: Highlight) {
    // A selection over two pages has one box for each line. The pop-up belongs to the last one.
    const boxes = rangesOf(root, span).flatMap((range) => [...range.getClientRects()]);
    const anchor = boxes.findLast((box) => box.width > 0 && box.right > 0 && box.left < innerWidth);
    if (anchor) {
      onpick({ span, text, anchor, highlight });
    }
  }

  function handleClick(event: MouseEvent) {
    if (selected() || (event.target as Element).closest("a, button")) {
      return;
    }
    const place = placeAt(root, event.clientX, event.clientY);
    // The newest highlight is on top.
    const highlight = place && highlights.findLast((h) => contains(h, place.block, place.offset));
    if (highlight) {
      pick(highlight, highlight.quote, highlight);
    }
  }

  /** Shift and an arrow key change a selection. */
  function handleKeyUp(event: KeyboardEvent) {
    if (event.key === "Shift") {
      pickSelection();
    }
  }

  function copy(event: ClipboardEvent) {
    const range = selected();
    const span = range && spanOf(root, range);
    if (span) {
      event.preventDefault();
      copyText(textOf(root, span)).catch((error) => console.error("copy selection", error));
    }
  }
</script>

<!-- A drag can end outside the text. The selection is ready only after the event. -->
<svelte:window onpointerup={endSelection} onkeyup={handleKeyUp} />
<svelte:document oncopy={copy} />

<!-- The keyboard opens a highlight from the Notes list. -->
<!-- svelte-ignore a11y_no_static_element_interactions, a11y_click_events_have_key_events -->
<div onclick={handleClick} onpointerdown={() => (isSelecting = true)} bind:this={root}>
  {@render children()}
</div>

<style>
  div {
    display: contents;
  }
</style>
