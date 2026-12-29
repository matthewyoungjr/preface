<script lang="ts">
  import { untrack } from "svelte";
  import type { Highlight } from "../api/reader";
  import { changeSettings, settings } from "../ui/settings.svelte";
  import CopyButton from "./CopyButton.svelte";
  import { colors } from "./marks.svelte";
  import PlainButton from "./PlainButton.svelte";
  import Popup from "./Popup.svelte";

  interface Props {
    anchor: DOMRect;
    text: string;
    highlight: Pick<Highlight, "color" | "note"> | undefined;
    /** True when the keyboard opened the pop-up. */
    takesFocus: boolean;
    onsave: (color: string, note: string) => void;
    /** Called with each note that is not saved yet. */
    onwrite: (color: string, note: string) => void;
    onremove: () => void;
  }

  let { anchor, text, highlight, takesFocus, onsave, onwrite, onremove }: Props = $props();
  let note = $state(untrack(() => highlight?.note ?? ""));

  let field: HTMLTextAreaElement;

  $effect(() => {
    if (takesFocus) {
      field.focus();
    }
  });

  const color = $derived(highlight?.color ?? settings.highlightColor);

  export function hasNewNote(): boolean {
    return note.trim() !== (highlight?.note ?? "");
  }

  export function save() {
    onsave(color, note.trim());
  }

  function choose(next: string) {
    changeSettings({ highlightColor: next });
    onsave(next, note.trim());
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key === "Enter" && !event.shiftKey && !event.isComposing) {
      event.preventDefault();
      save();
    }
  }
</script>

<Popup label={highlight ? "Highlight" : "Selected text"} {anchor}>
  <div class="top">
    {#each colors as choice (choice)}
      <button
        type="button"
        class="color"
        aria-label="Highlight {choice}"
        aria-pressed={highlight ? highlight.color === choice : undefined}
        onclick={() => choose(choice)}
      >
        <span style:background="var(--mark-{choice}-button)"></span>
      </button>
    {/each}
    <div class="actions">
      {#if highlight}
        <PlainButton onclick={onremove}>Remove</PlainButton>
      {/if}
      <CopyButton text={() => text} />
    </div>
  </div>
  <textarea
    rows="1"
    aria-label="Note"
    placeholder={highlight ? "Add a note" : "Add a note or pick a colour"}
    bind:value={note}
    bind:this={field}
    oninput={() => onwrite(color, note.trim())}
    onkeydown={handleKey}
  ></textarea>
</Popup>

<style>
  .top {
    display: flex;
    align-items: center;
    padding: 6px 10px 0;
  }

  .color {
    display: grid;
    width: 44px;
    height: 44px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    place-items: center;
    cursor: default;
  }

  .color span {
    width: 22px;
    height: 22px;
    border-radius: 50%;
  }

  .color[aria-pressed="true"] span {
    outline: 2px solid var(--ink);
    outline-offset: 2px;
  }

  .actions {
    display: flex;
    gap: 20px;
    margin-left: auto;
    padding-right: 10px;
  }

  textarea {
    display: block;
    box-sizing: border-box;
    width: calc(100% - 32px);
    max-height: 140px;
    margin: 4px 16px 14px;
    padding: 9px 0;
    border: 0;
    border-bottom: 1px solid var(--line);
    border-radius: 0;
    background: none;
    color: var(--ink);
    font: inherit;
    line-height: 20px;
    resize: none;
    field-sizing: content;
  }

  textarea:focus {
    outline: none;
    border-bottom-color: var(--accent);
  }

  textarea::placeholder {
    color: var(--secondary-text);
  }
</style>
