<script lang="ts">
  import type { PageBlock } from "../api/reader";
  import PlainButton from "../ui/PlainButton.svelte";
  import CopyButton from "./CopyButton.svelte";

  let { block, canCopy, onclose }: { block: PageBlock; canCopy: boolean; onclose: () => void } = $props();

  let dialog: HTMLDialogElement;
  let content = $state<HTMLElement>();
  let caption = $state("");

  const isCode = $derived(block.kind === "code");

  // A modal dialog keeps the focus inside, closes on Escape and then returns the focus.
  $effect(() => {
    dialog.showModal();
    caption = content?.querySelector("figcaption")?.textContent.trim() ?? "";
  });
</script>

<dialog class={{ code: isCode }} bind:this={dialog} {onclose} aria-label={isCode ? "Enlarged code" : "Enlarged figure"}>
  <header>
    <p>{isCode ? block.language || "Code" : caption}</p>
    {#if isCode && canCopy}
      <CopyButton text={() => content!.textContent} />
    {/if}
    <PlainButton onclick={() => dialog.close()}>Back to page</PlainButton>
  </header>
  <!-- The keyboard can scroll a long listing only when it can reach it. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div class="space" tabindex={isCode ? 0 : undefined}>
    <!-- Go has cleaned this HTML. -->
    <div class="content numbered" bind:this={content}>{@html block.html}</div>
  </div>
</dialog>

<style>
  dialog {
    width: 100vw;
    max-width: none;
    height: 100vh;
    max-height: none;
    padding: 0;
    border: 0;
    background: var(--background);
    color: var(--ink);
    animation: fade-in var(--soft);
  }

  dialog[open] {
    display: flex;
    flex-direction: column;
  }

  .code {
    background: var(--code-background);
  }

  header {
    --wails-draggable: drag;
    display: flex;
    flex: none;
    align-items: center;
    gap: 20px;
    height: 56px;
    padding: 0 50px 0 var(--window-buttons);
    font-size: 13px;
  }

  p {
    flex: 1;
    overflow: hidden;
    color: var(--secondary-text);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .space {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    overflow: auto;
    min-height: 0;
    padding: 4px 40px 40px;
  }

  .code .space {
    padding-top: 24px;
    align-items: flex-start;
    justify-content: flex-start;
    outline-offset: -2px;
  }

  .space :global(pre) {
    margin: 0;
    font: 20px/34px var(--code-font);
    tab-size: 4;
  }

  .content :global(:is(pre code, figure)) {
    font: inherit;
  }

  .content :global(figure) {
    margin: 0;
  }

  .content :global(figcaption) {
    display: none;
  }

  /* The importer gives a figure its printed width. Here it takes the space that the design leaves for it. */
  .content :global(figure img) {
    display: block;
    width: 78vw !important;
    height: 54vh;
    object-fit: contain;
  }
</style>
