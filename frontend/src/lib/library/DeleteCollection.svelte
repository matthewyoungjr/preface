<script lang="ts">
  import type { Collection } from "../api/library";
  import Button from "../ui/Button.svelte";
  import Dialog from "../ui/Dialog.svelte";
  import { library } from "./library.svelte";

  let { collection, onclose }: { collection: Collection; onclose: () => void } = $props();
  let dialog: Dialog;
  let problem = $state("");

  async function remove() {
    try {
      await library.removeCollection(collection.id);
      dialog.close();
    } catch (error) {
      console.error("delete collection", error);
      problem = "The collection couldn’t be deleted. Try again.";
    }
  }
</script>

<Dialog title="Delete {collection.name}?" {problem} bind:this={dialog} {onclose}>
  <p>Its books stay in your library.</p>
  {#snippet actions()}
    <Button onclick={() => dialog.close()}>Keep collection</Button>
    <Button look="danger" onclick={remove}>Delete collection</Button>
  {/snippet}
</Dialog>

<style>
  p {
    color: var(--secondary-text);
  }
</style>
