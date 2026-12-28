<script lang="ts">
  import type { NotebookEntry } from "../api/notebook";
  import PlainButton from "../reader/PlainButton.svelte";

  interface Props {
    entry: NotebookEntry;
    onopen: () => void;
    onedit: (button: HTMLElement) => void;
    onremove: () => void;
  }

  let { entry, onopen, onedit, onremove }: Props = $props();
  const place = $derived([entry.title, entry.chapter].filter(Boolean).join(", "));
</script>

<li>
  {#if entry.removed}
    <div class="passage">
      {@render passage()}
      <span class="place">This book was removed from your library</span>
    </div>
  {:else}
    <button type="button" class="passage" onclick={onopen}>{@render passage()}</button>
  {/if}
  <div class="actions">
    <PlainButton onclick={(event) => onedit(event.currentTarget)}>Edit</PlainButton>
    <PlainButton onclick={onremove}>Remove</PlainButton>
  </div>
</li>

{#snippet passage()}
  {#each entry.parts ?? [] as part}
    <span class={["part", { code: part.isCode }]}><mark style:background="var(--mark-{entry.color})">{part.text}</mark></span>
  {/each}
  {#if entry.note}
    <span class="note">{entry.note}</span>
  {/if}
  <span class="place">{place}</span>
{/snippet}

<style>
  li {
    margin-bottom: 8px;
    animation: fade-in var(--soft);
  }

  .passage {
    display: block;
    box-sizing: border-box;
    width: calc(100% + 24px);
    margin: 0 -12px;
    padding: 8px 12px;
    border: 0;
    border-radius: 8px;
    background: none;
    color: var(--ink);
    font: inherit;
    text-align: left;
    overflow-wrap: anywhere;
    cursor: default;
  }

  button.passage:hover {
    background: var(--panel);
  }

  .part,
  .note,
  .place {
    display: block;
  }

  .part {
    margin-bottom: 8px;
    font: 18px/1.6 var(--book-font);
    white-space: pre-line;
  }

  .code {
    font: 14px/1.7 var(--code-font);
    white-space: pre-wrap;
  }

  mark {
    padding: 2px 0;
    color: var(--marked-text);
    -webkit-box-decoration-break: clone;
    box-decoration-break: clone;
  }

  .note {
    margin-bottom: 2px;
    white-space: pre-wrap;
  }

  .place {
    color: var(--secondary-text);
  }

  /* The buttons show on hover, and when the keyboard reaches them. Their space stays, so nothing moves. */
  .actions {
    display: flex;
    gap: 16px;
    height: 24px;
    opacity: 0;
    color: var(--secondary-text);
    font-size: 12px;
    transition: opacity var(--quick);
  }

  li:is(:hover, :focus-within) .actions {
    opacity: 1;
  }
</style>
