<script lang="ts">
  import type { LostHighlight } from "../api/library";
  import Button from "../ui/Button.svelte";
  import Dialog from "../ui/Dialog.svelte";

  let { lost, onclose }: { lost: LostHighlight[]; onclose: () => void } = $props();
  let dialog: Dialog;

  const title = $derived(lost.length === 1 ? "1 highlight wasn’t found" : `${lost.length} highlights weren’t found`);
</script>

<Dialog {title} bind:this={dialog} {onclose}>
  <p>The app converted your PDFs again and couldn’t find these passages in the new text. They stay in your Notebook, with their notes.</p>
  <!-- The keyboard can scroll the list only when it can have the focus. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <ul tabindex="0" aria-label="Highlights that weren’t found">
    {#each lost as { id, title, quote } (id)}
      <li>
        <blockquote>{quote}</blockquote>
        <p>{title}</p>
      </li>
    {/each}
  </ul>
  {#snippet actions()}
    <Button autofocus onclick={() => dialog.close()}>Close</Button>
  {/snippet}
</Dialog>

<style>
  p {
    color: var(--secondary-text);
  }

  ul {
    max-height: 40vh;
    margin-top: 16px;
    overflow-y: auto;
    list-style: none;
  }

  li {
    padding: 12px 0;
    border-top: 1px solid var(--line);
  }

  li p {
    font-size: 12px;
  }

  blockquote {
    display: -webkit-box;
    margin: 0 0 4px;
    overflow: hidden;
    font-family: var(--book-font);
    overflow-wrap: anywhere;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
    line-clamp: 3;
  }
</style>
