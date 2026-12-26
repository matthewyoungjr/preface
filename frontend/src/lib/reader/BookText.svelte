<script lang="ts">
  import type { PageBlock } from "../api/reader";
  import { settings } from "../ui/settings.svelte";
  import { layOutColumns, placeOf } from "./columns";
  import LinkAddress from "./LinkAddress.svelte";
  import Figure from "./Figure.svelte";
  import Listing from "./Listing.svelte";
  import { pagesInWidth } from "./pages";
  import type { Reading } from "./reading.svelte";
  import { moveSideways, updateWideBlocks, wideBlocks } from "./sideways";
  import "./book-text.css";

  interface Props {
    reading: Reading;
    language: string;
    onlink: (href: string) => void;
    onenlarge: (block: PageBlock) => void;
  }

  let { reading, language, onlink, onenlarge }: Props = $props();

  const widest = 1040;
  const keyStep = 60;

  let width = $state(0);
  let height = $state(0);
  let flow: HTMLElement;
  let address = $state("");

  // The layout depends on each of these.
  const look = $derived(
    [settings.textSize, settings.typeface, settings.spacing, settings.longLines, settings.lineNumbers].join(),
  );

  $effect(() => {
    void look;
    if (reading.blocks.length === 0 || width === 0) {
      return;
    }
    const size = [Math.min(width, widest), height, pagesInWidth(width, settings.pages)] as const;
    let stale = false;
    void whenImagesAreReady().then(() => {
      if (!stale) {
        reading.arrange(layOutColumns(flow, ...size));
        updateWideBlocks(flow);
        removeNoteLinks();
      }
    });
    return () => (stale = true);
  });

  /** An image has no height before it loads, and the pages depend on it. */
  async function whenImagesAreReady() {
    const loading = [...flow.querySelectorAll("img")].filter((image) => !image.complete);
    await Promise.all(loading.map((image) => new Promise((done) => (image.onload = image.onerror = done))));
  }

  // P1 shows notes in a pop-up. Until then, a marker must not look like a link that works.
  function removeNoteLinks() {
    flow.querySelectorAll("a[data-note]").forEach((marker) => marker.removeAttribute("href"));
  }

  function linkAt(event: Event): HTMLAnchorElement | null {
    return event.target instanceof Element ? event.target.closest<HTMLAnchorElement>("a[href]") : null;
  }

  function handleClick(event: MouseEvent) {
    const link = linkAt(event);
    if (link) {
      event.preventDefault();
      onlink(link.getAttribute("href")!);
    }
  }

  function showAddress(event: Event) {
    const href = linkAt(event)?.getAttribute("href") ?? "";
    address = href.startsWith("#") ? "" : href;
  }

  /** The Tab key can reach a link or a block on another page. Then that page must show. */
  function handleFocus(event: FocusEvent) {
    showAddress(event);
    const place = placeOf(event.target as Element);
    if (place) {
      reading.showPlace(place);
    }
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

<div class="area" bind:clientWidth={width} bind:clientHeight={height}>
  <!-- The handlers catch events from the links and wide blocks inside, which the keyboard can reach. -->
  <!-- svelte-ignore a11y_no_static_element_interactions, a11y_click_events_have_key_events -->
  <div
    class={["book-text", { ready: reading.pages }]}
    lang={language || undefined}
    bind:this={flow}
    onclick={handleClick}
    onauxclick={handleClick}
    onpointerover={showAddress}
    onpointerleave={() => (address = "")}
    onfocusin={handleFocus}
    onfocusout={() => (address = "")}
    onwheel={handleWheel}
    onkeydown={handleKey}
  >
    {#each reading.blocks as block (block)}
      {#if block.kind === "code"}
        <Listing {block} onenlarge={() => onenlarge(block)} />
      {:else if block.html.startsWith("<figure")}
        <Figure {block} onenlarge={() => onenlarge(block)} />
      {:else}
        <!-- Go has cleaned this HTML. -->
        <div data-block={block.number} data-kind={block.kind}>{@html block.html}</div>
      {/if}
    {/each}
  </div>
</div>
{#if address}
  <LinkAddress {address} />
{/if}

<style>
  /* Clip and not hidden: a hidden box can still scroll when the focus moves, and then the pages shift. */
  .area {
    overflow: clip;
    max-width: 1040px;
    height: 100%;
    margin: 0 auto;
  }

  .book-text {
    visibility: hidden;
  }

  .ready {
    visibility: visible;
  }
</style>
