<script lang="ts">
  import type { BookSummary } from "../api/library";
  import { notSaved } from "../ui/messages";
  import { library } from "./library.svelte";

  let { book, look }: { book: BookSummary; look: "list" | "buttons" } = $props();
  let failed = $state(false);

  async function put(collectionId: string, isIn: boolean) {
    failed = false;
    try {
      await library.putInCollection(collectionId, book.id, isIn);
    } catch (error) {
      console.error("change collections", error);
      failed = true;
    }
  }
</script>

<fieldset class={look}>
  <legend>Collections</legend>
  {#each library.collections as { id, name } (id)}
    <label>
      <input
        class={{ "visually-hidden": look === "buttons" }}
        type="checkbox"
        checked={book.collections?.includes(id)}
        onchange={(event) => put(id, event.currentTarget.checked)}
      />
      <span>{name}</span>
    </label>
  {:else}
    <p>{look === "list" ? "Make one in the left column first." : "You have no collections yet. Make one in the list view of the library."}</p>
  {/each}
  {#if failed}
    <p class="failed" role="alert">{notSaved}</p>
  {/if}
</fieldset>

<style>
  fieldset {
    margin: 0;
    padding: 0;
    border: 0;
  }

  /* A float makes the legend a normal part of the layout. */
  legend {
    float: left;
    width: 100%;
    padding: 0;
    color: var(--secondary-text);
  }

  label {
    position: relative;
  }

  span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  p {
    clear: both;
    color: var(--secondary-text);
    font-size: 13px;
  }

  .failed {
    color: var(--danger);
  }

  .list {
    overflow-y: auto;
    max-height: 240px;
    padding: 6px 0;
  }

  .list legend {
    padding: 4px 10px;
    font-size: 12px;
  }

  .list label {
    display: flex;
    clear: both;
    align-items: center;
    gap: 10px;
    padding: 8px 10px;
    border-radius: 8px;
  }

  .list label:hover {
    background: var(--line);
  }

  .list input {
    flex: none;
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--accent);
  }

  .list p {
    padding: 6px 10px;
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }

  .buttons legend {
    margin-bottom: 8px;
    font-size: 13px;
  }

  .buttons label {
    max-width: 100%;
    padding: 11px 16px;
    border-radius: 22px;
    box-shadow: inset 0 0 0 1px var(--secondary-text);
    line-height: 20px;
  }

  .buttons label:hover {
    box-shadow: inset 0 0 0 1px var(--ink);
  }

  .buttons label:has(:checked) {
    background: var(--mark-blue);
    box-shadow: inset 0 0 0 1px var(--accent);
  }

  .buttons label:has(:focus-visible) {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .buttons span {
    display: block;
  }
</style>
