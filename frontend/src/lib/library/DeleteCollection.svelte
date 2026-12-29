<script lang="ts">
  import type { Collection } from "../api/library";
  import Button from "../ui/Button.svelte";
  import Dialog from "../ui/Dialog.svelte";
  import { library } from "./library.svelte";

  let { collection, onclose }: { collection: Collection; onclose: () => void } = $props();
  let dialog: Dialog;
  let failed = $state(false);

  async function remove() {
    try {
      await library.removeCollection(collection.id);
      dialog.close();
    } catch (error) {
      console.error("delete collection", error);
      failed = true;
    }
  }
</script>

<Dialog title="Delete {collection.name}?" bind:this={dialog} {onclose}>
  <p>Its books stay in your library.</p>
  {#if failed}
    <p class="failed" role="alert">The collection couldn’t be deleted. Try again.</p>
  {/if}
  {#snippet actions()}
    <Button onclick={() => dialog.close()}>Keep collection</Button>
    <Button look="danger" onclick={remove}>Delete collection</Button>
  {/snippet}
</Dialog>

<style>
  p {
    color: var(--secondary-text);
  }

  .failed {
    margin-top: 12px;
    color: var(--danger);
  }
</style>
