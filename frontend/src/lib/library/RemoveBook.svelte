<script lang="ts">
  import type { BookSummary } from "../api/library";
  import Button from "../ui/Button.svelte";
  import Dialog from "../ui/Dialog.svelte";
  import { library } from "./library.svelte";

  interface Props {
    book: BookSummary;
    onclose: () => void;
  }

  let { book, onclose }: Props = $props();
  let dialog: Dialog;
  let failed = $state(false);
  let withHighlights = $state(false);

  async function remove() {
    try {
      await library.remove(book.id, withHighlights);
      dialog.close();
    } catch (error) {
      console.error("remove book", error);
      failed = true;
    }
  }
</script>

<Dialog title="Remove {book.title}?" bind:this={dialog} {onclose}>
  <p>Quire deletes its copy of the book, with your place and your bookmarks. Your original file isn’t touched.</p>
  <p class="notes">
    {withHighlights
      ? "Your highlights and notes from this book are deleted too, also in the Notebook."
      : "Your highlights and notes from this book stay in the Notebook."}
  </p>
  <label><input type="checkbox" bind:checked={withHighlights} />Also delete my highlights and notes</label>
  {#if failed}
    <p class="failed" role="alert">The book couldn't be removed. Try again.</p>
  {/if}
  {#snippet actions()}
    <Button onclick={() => dialog.close()}>Keep book</Button>
    <Button look="danger" onclick={remove}>Remove book</Button>
  {/snippet}
</Dialog>

<style>
  p {
    color: var(--secondary-text);
  }

  .notes {
    margin-top: 10px;
  }

  label {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-top: 20px;
  }

  input {
    width: 18px;
    height: 18px;
    margin: 0 0 0 4px;
    accent-color: var(--accent);
  }

  .failed {
    margin-top: 12px;
    color: var(--danger);
  }
</style>
