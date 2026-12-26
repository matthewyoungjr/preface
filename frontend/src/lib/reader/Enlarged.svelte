<script lang="ts">
  import type { PageBlock } from "../api/reader";
  import CopyButton from "./CopyButton.svelte";
  import PlainButton from "./PlainButton.svelte";

  let { block, onclose }: { block: PageBlock; onclose: () => void } = $props();

  let dialog: HTMLDialogElement;
  let content = $state<HTMLElement>();
  let caption = $state("");
  let lineCount = $state(0);

  const isCode = $derived(block.kind === "code");

  // A modal dialog keeps the focus inside, closes on Escape and then returns the focus.
  $effect(() => {
    dialog.showModal();
    caption = content?.querySelector("figcaption")?.textContent.trim() ?? "";
    lineCount = content?.textContent.replace(/\n$/, "").split("\n").length ?? 0;
  });
</script>

<dialog class={{ code: isCode }} bind:this={dialog} {onclose} aria-label={isCode ? "Enlarged code" : "Enlarged figure"}>
  <header>
    <p>{isCode ? block.language || "Code" : caption}</p>
    {#if isCode}
      <CopyButton text={() => content!.textContent} />
    {/if}
    <PlainButton onclick={() => dialog.close()}>Back to page</PlainButton>
  </header>
  <!-- The keyboard can scroll a long listing only when it can reach it. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div class="space" tabindex={isCode ? 0 : undefined}>
    {#if isCode}
      <pre class="numbers" aria-hidden="true">{Array.from({ length: lineCount }, (_, i) => i + 1).join("\n")}</pre>
    {/if}
    <!-- Go has cleaned this HTML. -->
    <div class="content" bind:this={content}>{@html block.html}</div>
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
    padding: 0 50px 0 92px;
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
    align-items: flex-start;
    justify-content: center;
    overflow: auto;
    min-height: 0;
    padding: 24px 40px 40px;
  }

  .code .space {
    justify-content: flex-start;
    outline-offset: -2px;
  }

  .space :global(pre) {
    margin: 0;
    font: 20px/34px var(--code-font);
    tab-size: 4;
  }

  .numbers {
    flex: none;
    min-width: 60px;
    padding-right: 24px;
    color: var(--secondary-text);
    user-select: none;
    -webkit-user-select: none;
  }

  .content {
    height: 100%;
  }

  .content :global(:is(pre code, figure)) {
    font: inherit;
  }

  .content :global(figure) {
    height: 100%;
    margin: 0;
  }

  .content :global(figcaption) {
    display: none;
  }

  /* The importer gives a figure its printed width. Here it takes all the space. */
  .content :global(figure img) {
    width: calc(100vw - 80px) !important;
    height: 100%;
    object-fit: contain;
  }
</style>
