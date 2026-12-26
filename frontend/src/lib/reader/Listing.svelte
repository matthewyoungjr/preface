<script lang="ts">
  import type { PageBlock } from "../api/reader";
  import CopyButton from "./CopyButton.svelte";
  import PlainButton from "./PlainButton.svelte";

  let { block, onenlarge }: { block: PageBlock; onenlarge: () => void } = $props();
  let code: HTMLElement;
</script>

<div class="listing" data-frame>
  <div class="top">
    <span>{block.language || "Code"}</span>
    <CopyButton text={() => code.textContent} />
    <PlainButton onclick={onenlarge}>Enlarge</PlainButton>
  </div>
  <!-- Go has cleaned this HTML. -->
  <div data-block={block.number} data-kind="code" bind:this={code}>{@html block.html}</div>
</div>

<style>
  .top {
    display: flex;
    gap: 16px;
    margin-top: -6px;
    padding: 0 14px 8px;
    color: var(--secondary-text);
    font: 12px/18px -apple-system, system-ui, sans-serif;
    hyphens: none;
    -webkit-hyphens: none;
    break-after: avoid;
  }

  span {
    margin-right: auto;
  }
</style>
