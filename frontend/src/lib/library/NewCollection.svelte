<script lang="ts">
  import TextField from "../ui/TextField.svelte";
  import { library } from "./library.svelte";

  let name = $state("");
  let problem = $state("");

  async function add(event: SubmitEvent) {
    event.preventDefault();
    if (name.trim() === "") {
      return;
    }
    problem = library.nameProblem(name);
    if (problem) {
      return;
    }
    try {
      await library.addCollection(name);
      name = "";
    } catch (error) {
      console.error("add collection", error);
      problem = "The collection couldn’t be saved. Try again.";
    }
  }
</script>

<form onsubmit={add}>
  <TextField label="New collection" maxlength={60} bind:value={name} oninput={() => (problem = "")} />
  {#if problem}
    <p role="alert">{problem}</p>
  {/if}
</form>

<style>
  form {
    margin-top: 8px;
  }

  p {
    margin-top: 8px;
    color: var(--danger);
    font-size: 13px;
  }
</style>
