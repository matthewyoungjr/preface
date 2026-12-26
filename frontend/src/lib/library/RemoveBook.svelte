<script lang="ts">
  import type { BookSummary } from "../api/library";
  import Button from "../ui/Button.svelte";
  import { library } from "./library.svelte";

  interface Props {
    book: BookSummary;
    onclose: () => void;
  }

  let { book, onclose }: Props = $props();
  let dialog: HTMLDialogElement;
  let failed = $state(false);
  let withHighlights = $state(false);

  // A modal dialog keeps the focus inside, closes on Escape and then returns the focus.
  $effect(() => dialog.showModal());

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

<dialog bind:this={dialog} {onclose} aria-labelledby="remove-title">
  <h2 id="remove-title">Remove {book.title}?</h2>
  <p>The app deletes its copy of the book. Your original file isn't touched.</p>
  <label><input type="checkbox" bind:checked={withHighlights} />Also delete my highlights and notes</label>
  {#if failed}
    <p class="failed" role="alert">The book couldn't be removed. Try again.</p>
  {/if}
  <div>
    <Button onclick={() => dialog.close()}>Keep book</Button>
    <Button look="danger" onclick={remove}>Remove book</Button>
  </div>
</dialog>

<style>
  dialog {
    width: 400px;
    padding: 24px;
    border: 0;
    border-radius: 16px;
    background: var(--panel);
    color: var(--ink);
    box-shadow: 0 12px 48px var(--shadow);
  }

  dialog::backdrop {
    background: var(--backdrop);
  }

  h2 {
    margin-bottom: 6px;
    font: 400 24px/1.3 var(--book-font);
    overflow-wrap: anywhere;
  }

  p {
    color: var(--secondary-text);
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

  div {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 20px;
    margin-top: 24px;
  }
</style>
