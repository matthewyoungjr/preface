<script lang="ts">
  import { untrack } from "svelte";
  import type { Collection } from "../api/library";
  import Button from "../ui/Button.svelte";
  import Dialog from "../ui/Dialog.svelte";
  import TextField from "../ui/TextField.svelte";
  import { library } from "./library.svelte";

  let { collection, onclose }: { collection: Collection; onclose: () => void } = $props();

  let dialog: Dialog;
  let field: TextField;
  let name = $state(untrack(() => collection.name));
  let problem = $state("");

  $effect(() => field.select());

  async function rename(event?: SubmitEvent) {
    event?.preventDefault();
    problem = name.trim() === "" ? "Write a name first." : library.nameProblem(name, collection.id);
    if (problem) {
      return;
    }
    try {
      await library.renameCollection(collection.id, name);
      dialog.close();
    } catch (error) {
      console.error("rename collection", error);
      problem = "The name couldn’t be saved. Try again.";
    }
  }
</script>

<Dialog title="Rename collection" bind:this={dialog} {onclose}>
  <form onsubmit={rename}>
    <TextField label="Name" maxlength={60} bind:value={name} bind:this={field} oninput={() => (problem = "")} />
  </form>
  {#if problem}
    <p role="alert">{problem}</p>
  {/if}
  {#snippet actions()}
    <Button onclick={() => dialog.close()}>Cancel</Button>
    <Button look="primary" onclick={() => rename()}>Rename</Button>
  {/snippet}
</Dialog>

<style>
  form {
    margin-top: 14px;
  }

  p {
    margin-top: 12px;
    color: var(--danger);
  }
</style>
