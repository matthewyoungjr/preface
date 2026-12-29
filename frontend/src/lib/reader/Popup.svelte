<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    label: string;
    /** The place in the window that the pop-up belongs to. */
    anchor: DOMRect;
    /** In pixels. */
    width?: number;
    children: Snippet;
  }

  let { label, anchor, width = 320, children }: Props = $props();

  const space = 10;
  const edge = 12;

  let height = $state(0);

  const left = $derived(Math.max(edge, Math.min(anchor.left + anchor.width / 2 - width / 2, innerWidth - width - edge)));
  const fitsBelow = $derived(anchor.bottom + space + height + edge <= innerHeight);
  const top = $derived(Math.max(edge, fitsBelow ? anchor.bottom + space : anchor.top - space - height));
</script>

<div class="popup" role="dialog" aria-label={label} style="left: {left}px; top: {top}px; width: {width}px" bind:offsetHeight={height}>
  {@render children()}
</div>

<style>
  .popup {
    position: fixed;
    z-index: 1;
    border-radius: 14px;
    background: var(--panel);
    box-shadow:
      0 0 0 1px var(--line),
      0 18px 48px var(--shadow);
    font-size: 14px;
    animation: rise-in var(--quick);
  }
</style>
