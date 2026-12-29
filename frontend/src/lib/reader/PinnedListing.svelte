<script lang="ts">
  import type { PageBlock } from "../api/reader";
  import PlainButton from "../ui/PlainButton.svelte";
  import CopyButton from "./CopyButton.svelte";

  interface Props {
    block: PageBlock;
    canCopy: boolean;
    /** The panel lies below the page, and not beside it. */
    below: boolean;
    onshow: () => void;
    onunpin: () => void;
  }

  let { block, canCopy, below, onshow, onunpin }: Props = $props();
  let code: HTMLElement;

  /** The left and right keys scroll long lines. When all lines fit, they turn the page. */
  function handleKey(event: KeyboardEvent) {
    const area = event.currentTarget as HTMLElement;
    if (area.scrollWidth > area.clientWidth && ["ArrowLeft", "ArrowRight"].includes(event.key)) {
      event.stopPropagation();
    }
  }
</script>

<aside class={{ below }} aria-label="Pinned code">
  <header>
    <p>{block.language || "Code"}, pinned</p>
    <PlainButton onclick={onshow}>Show in book</PlainButton>
    {#if canCopy}
      <CopyButton text={() => code.textContent} />
    {/if}
    <span class="unpin"><PlainButton onclick={onunpin}>Unpin</PlainButton></span>
  </header>
  <!-- The keyboard can scroll a long listing only when it can reach it. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div class="space" role="region" aria-label="Code" tabindex="0" onkeydown={handleKey}>
    <!-- Go has cleaned this HTML. -->
    <div class={["pinned numbered", { locked: !canCopy }]} bind:this={code}>{@html block.html}</div>
  </div>
</aside>

<style>
  aside {
    display: flex;
    flex: none;
    flex-direction: column;
    width: 41%;
    margin: 20px 20px 20px 0;
    border-radius: 10px;
    background: var(--code-background);
    animation: slide-from-right var(--soft);
  }

  .below {
    width: auto;
    height: 40%;
    margin: 0 20px 20px;
    animation-name: rise-in;
  }

  @keyframes slide-from-right {
    from {
      opacity: 0;
      transform: translateX(12px);
    }
  }

  header {
    display: flex;
    flex: none;
    gap: 16px;
    padding: 16px 20px 12px;
    color: var(--secondary-text);
    font-size: 13px;
    white-space: nowrap;
  }

  p {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .unpin {
    color: var(--accent);
  }

  .space {
    flex: 1;
    overflow: auto;
    min-height: 0;
    padding: 12px 20px 20px;
    border-radius: 10px;
    outline-offset: -2px;
  }

  /* A selection would copy wrong characters. */
  .locked {
    user-select: none;
    -webkit-user-select: none;
  }

  .pinned :global(pre) {
    margin: 0;
    font: 15px/26px var(--code-font);
    tab-size: 4;
  }

  .pinned :global(pre code) {
    font: inherit;
  }
</style>
