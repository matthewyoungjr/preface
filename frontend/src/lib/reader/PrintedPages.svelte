<script lang="ts">
  import { untrack } from "svelte";
  import { pageAddress } from "../api/reader";
  import { settings } from "../ui/settings.svelte";
  import { gap, pagesInWidth } from "./pages";
  import { border, fit, layOutPrinted, pageSpace, type Size } from "./printed";
  import type { Reading } from "./reading.svelte";

  let { reading, sizes }: { reading: Reading; sizes: Size[] } = $props();

  // Go draws a page again for each new width, so wait until the window keeps its size.
  const settleDelay = 150;

  let width = $state(0);
  let height = $state(0);
  let drawnArea = $state.raw<Size>();
  let track: HTMLElement;

  const visible = $derived(pagesInWidth(width, settings.pages));
  const step = $derived((width + gap) / visible);
  const range = $derived(reading.book.sections![reading.section]);
  const first = $derived(range.firstPage);

  // The pages on screen, with the ones before and after them. They can belong to other sections.
  const near = $derived(numbersAround(first + reading.page));
  const shown = $derived(near.filter((page) => page >= first && page <= range.lastPage));

  $effect(() => {
    const { blocks } = reading;
    const layout = [range, width, visible] as const;
    if (blocks.length > 0 && width > 0) {
      untrack(() => reading.arrange(layOutPrinted(track, blocks, ...layout)));
    }
  });

  $effect(() => {
    const area = { width, height };
    if (width === 0) {
      return;
    }
    const timer = setTimeout(() => (drawnArea = area), untrack(() => drawnArea) ? settleDelay : 0);
    return () => clearTimeout(timer);
  });

  $effect(() => {
    for (const page of near.filter((page) => !shown.includes(page))) {
      new Image().src = address(page);
    }
  });

  function numbersAround(page: number): number[] {
    return Array.from({ length: visible * 3 }, (_, i) => page - visible + i).filter((n) => n >= 1 && n <= sizes.length);
  }

  function address(page: number): string {
    if (!drawnArea) {
      return "";
    }
    const { width } = fit(sizes[page - 1], pageSpace(drawnArea, visible));
    return pageAddress(reading.book.id, page, Math.round(width * devicePixelRatio));
  }

  /** Two pages stand next to each other, like an open book. One page stands in the middle. */
  function style(page: number): string {
    const space = pageSpace({ width, height }, visible);
    const size = fit(sizes[page - 1], space);
    const room = space.width - size.width;
    const isLeft = (page - first) % 2 === 0;
    const inset = visible === 1 ? room / 2 : isLeft ? room : 0;
    const left = Math.round((page - first) * step + inset);
    return `left: ${left}px; top: ${Math.round((height - size.height) / 2 - border)}px; width: ${size.width}px; height: ${size.height}px`;
  }
</script>

<div class="area" bind:clientWidth={width} bind:clientHeight={height}>
  <div class="track" bind:this={track}>
    {#if drawnArea && reading.pages}
      {#each shown as page (page)}
        <img src={address(page)} alt="Page {page}" style={style(page)} draggable="false" />
      {/each}
    {/if}
  </div>
</div>

<style>
  .area {
    overflow: clip;
    height: 100%;
  }

  .track {
    position: relative;
    height: 100%;
    transition: transform 220ms ease-out;
  }

  @media (prefers-reduced-motion: reduce) {
    .track {
      transition: none;
    }
  }

  img {
    --default-contextmenu: hide;
    position: absolute;
    box-sizing: content-box;
    border: 1px solid var(--line);
    background: var(--panel);
    /* A white page is too bright at night. */
    filter: brightness(var(--page-brightness));
  }
</style>
