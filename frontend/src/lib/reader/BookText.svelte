<script lang="ts">
  import type { PageBlock } from "../api/reader";
  import { settings } from "../ui/settings.svelte";
  import { layOutColumns, placeOf } from "./columns";
  import Figure from "./Figure.svelte";
  import Links from "./Links.svelte";
  import Listing from "./Listing.svelte";
  import { gap, pagesInWidth } from "./pages";
  import type { Reading } from "./reading.svelte";
  import type { Ruler } from "./ruler.svelte";
  import { moveSideways, updateWideBlocks, wideBlocks } from "./sideways";
  import "./book-text.css";

  interface Props {
    reading: Reading;
    ruler: Ruler;
    language: string;
    /** The number of pages that the reader wants to see. */
    wantedPages: number;
    /** The block number of the pinned listing, when it is in this section. */
    pinned: number | undefined;
    onlink: (href: string) => void;
    onnote: (key: string, mark: HTMLElement) => void;
    onlanguage: (block: PageBlock, label: HTMLElement) => void;
    onpin: (block: PageBlock) => void;
    onenlarge: (block: PageBlock) => void;
  }

  let { reading, ruler, language, wantedPages, pinned, onlink, onnote, onlanguage, onpin, onenlarge }: Props = $props();

  const widest = 1040;
  const keyStep = 60;

  let width = $state(0);
  let height = $state(0);
  let area: HTMLElement;
  let flow: HTMLElement;

  // From the start of one column to the start of the next.
  const columnStep = $derived((Math.min(width, widest) + gap) / pagesInWidth(width, wantedPages));

  // The layout depends on each of these.
  const look = $derived(
    [settings.textSize, settings.typeface, settings.spacing, settings.longLines, settings.lineNumbers].join(),
  );

  $effect(() => {
    void look;
    if (reading.blocks.length === 0 || width === 0) {
      return;
    }
    const size = [Math.min(width, widest), height, pagesInWidth(width, wantedPages)] as const;
    let stale = false;
    void whenImagesAreReady().then(() => {
      if (!stale) {
        reading.arrange(layOutColumns(flow, ...size));
        updateWideBlocks(flow);
      }
    });
    return () => (stale = true);
  });

  /** An image has no height before it loads, and the pages depend on it. */
  async function whenImagesAreReady() {
    const loading = [...flow.querySelectorAll("img")].filter((image) => !image.complete);
    await Promise.all(loading.map((image) => new Promise((done) => (image.onload = image.onerror = done))));
  }

  /** The Tab key can reach a link or a block on another page. Then that page must show. */
  function handleFocus(event: FocusEvent) {
    const place = placeOf(event.target as Element);
    if (place) {
      reading.showPlace(place);
    }
  }

  /** The hand on the mouse shakes a little, also when it only turns a page. */
  function moveRuler(event: PointerEvent) {
    if (reading.pages && Math.hypot(event.movementX, event.movementY) > 1) {
      const { left, top } = area.getBoundingClientRect();
      ruler.follow(Math.floor((event.clientX - left + gap / 2) / columnStep), event.clientY - top);
    }
  }

  function clearStyle({ column, top, bottom }: NonNullable<Ruler["clear"]>): string {
    return `left: ${column * columnStep}px; width: ${columnStep - gap}px; top: ${top}px; height: ${bottom - top}px`;
  }

  function wideBlockAt(event: Event): HTMLElement | null {
    return (event.target as Element).closest<HTMLElement>(wideBlocks);
  }

  function handleWheel(event: WheelEvent) {
    const block = wideBlockAt(event);
    if (block && Math.abs(event.deltaX) > Math.abs(event.deltaY)) {
      event.preventDefault();
      moveSideways(block, event.deltaX);
    }
  }

  function handleKey(event: KeyboardEvent) {
    const block = event.target as HTMLElement;
    const step = { ArrowLeft: -keyStep, ArrowRight: keyStep }[event.key];
    if (step && block.matches(wideBlocks)) {
      event.preventDefault();
      moveSideways(block, step);
    }
  }
</script>

<Links {onlink} {onnote}>
  <!-- The up and down keys also move the ruler. -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="area"
    style:max-width="{widest}px"
    bind:this={area}
    bind:clientWidth={width}
    bind:clientHeight={height}
    onpointermove={moveRuler}
  >
    <!-- The handlers catch events from the links and wide blocks inside, which the keyboard can reach. -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div
      class={["book-text", { ready: reading.pages, locked: !reading.book.canCopy }]}
      lang={language || undefined}
      bind:this={flow}
      onfocusin={handleFocus}
      onwheel={handleWheel}
      onkeydown={handleKey}
    >
      <!-- A listing with a new language keeps its elements, and so the focus. -->
      {#each reading.blocks as block (`${reading.section}.${block.number}`)}
        {#if block.kind === "code"}
          <Listing
            {block}
            canCopy={reading.book.canCopy}
            pinned={block.number === pinned}
            onlanguage={(label) => onlanguage(block, label)}
            onpin={() => onpin(block)}
            onenlarge={() => onenlarge(block)}
          />
        {:else if block.html.startsWith("<figure")}
          <Figure {block} onenlarge={() => onenlarge(block)} />
        {:else}
          <!-- Go has cleaned this HTML. -->
          <div data-block={block.number} data-kind={block.kind}>{@html block.html}</div>
        {/if}
      {/each}
    </div>
    {#if ruler.clear}
      <div class="clear" style={clearStyle(ruler.clear)}></div>
    {/if}
  </div>
</Links>

<style>
  /* Clip and not hidden: a hidden box can still scroll when the focus moves, and then the pages shift. */
  .area {
    position: relative;
    overflow: clip;
    height: 100%;
    margin: 0 auto;
    /* The page needs its own layer. Next to the pinned listing, WebKit leaves pages of a long listing blank without it. */
    will-change: transform;
  }

  .book-text {
    visibility: hidden;
  }

  /* The shadow dims everything around the clear lines. */
  .clear {
    position: absolute;
    box-shadow: 0 0 0 200vmax var(--veil);
    pointer-events: none;
  }

  .ready {
    /* Settings can cover the reader, and then this text must stay hidden too. */
    visibility: inherit;
    animation: fade-in var(--soft);
  }
</style>
