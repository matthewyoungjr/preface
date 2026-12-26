<script lang="ts">
  import Button from "../ui/Button.svelte";
  import Dialog from "../ui/Dialog.svelte";
  import { resetSettings } from "../ui/settings.svelte";

  let { onclose }: { onclose: () => void } = $props();
  let dialog: Dialog;

  function reset() {
    resetSettings();
    dialog.close();
  }
</script>

<Dialog title="Reset all settings?" bind:this={dialog} {onclose}>
  <p>Every setting goes back to its default. Your books, highlights, notes and places stay as they are.</p>
  {#snippet actions()}
    <Button onclick={() => dialog.close()}>Keep settings</Button>
    <Button look="danger" onclick={reset}>Reset settings</Button>
  {/snippet}
</Dialog>

<style>
  p {
    color: var(--secondary-text);
  }
</style>
