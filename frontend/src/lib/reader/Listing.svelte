<script lang="ts">
  import type { PageBlock } from "../api/reader";
  import PlainButton from "../ui/PlainButton.svelte";
  import CopyButton from "./CopyButton.svelte";

  interface Props {
    block: PageBlock;
    canCopy: boolean;
    pinned: boolean;
    onlanguage: (label: HTMLElement) => void;
    onpin: () => void;
    onenlarge: () => void;
  }

  let { block, canCopy, pinned, onlanguage, onpin, onenlarge }: Props = $props();
  let code: HTMLElement;
</script>

<div class="listing" data-frame>
  <div class="top">
    <span>
      <PlainButton
        title="Change the language"
        aria-label="{block.language || 'Code'}, change the language"
        aria-haspopup="dialog"
        onclick={(event) => onlanguage(event.currentTarget)}
      >
        {block.language || "Code"}
      </PlainButton>
    </span>
    <PlainButton onclick={onpin}>{pinned ? "Unpin" : "Pin"}</PlainButton>
    {#if canCopy}
      <CopyButton text={() => code.textContent} />
    {/if}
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
