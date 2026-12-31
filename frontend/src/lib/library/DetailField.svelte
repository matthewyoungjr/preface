<script lang="ts">
  import TextField from "../ui/TextField.svelte";

  interface Props {
    label: string;
    value: string;
    /** An empty text brings back the old one. */
    required?: boolean;
    /** A long text continues on the next line of the field. */
    wraps?: boolean;
    /** Called with a changed text when the reader leaves the field or presses Enter. */
    onsave: (value: string) => void;
    /** Called with each text that is not saved yet. */
    onwrite: (value: string) => void;
  }

  let { label, value, required = false, wraps = false, onsave, onwrite }: Props = $props();
  let text = $state("");

  $effect.pre(() => {
    text = value;
  });

  // The screen can close while the reader writes. During the removal the state can be old, so the save comes right after it.
  $effect(() => () => queueMicrotask(save));

  /** A pasted text can have line breaks. */
  const onOneLine = (text: string) => text.replace(/\s*[\r\n]\s*/g, " ");
  const write = (event: { currentTarget: { value: string } }) => onwrite(onOneLine(event.currentTarget.value));

  function save() {
    text = onOneLine(text).trim() || (required ? value : "");
    if (text !== value) {
      onsave(text);
    }
  }

  /** Escape leaves the field, so the next Escape can leave the screen. */
  function handleKey(event: KeyboardEvent & { currentTarget: HTMLElement }) {
    if (event.isComposing) {
      return;
    }
    if (event.key === "Enter") {
      event.preventDefault();
      save();
    }
    if (event.key === "Escape") {
      event.preventDefault();
      text = value;
      onwrite(value);
      event.currentTarget.blur();
    }
  }
</script>

<label>
  {label}
  {#if wraps}
    <textarea class="text-box" bind:value={text} oninput={write} onblur={save} onkeydown={handleKey}></textarea>
  {:else}
    <TextField
      {label}
      {required}
      placeholder=""
      maxlength={500}
      bind:value={text}
      oninput={write}
      onblur={save}
      onkeydown={handleKey}
    />
  {/if}
</label>

<style>
  label {
    display: grid;
    gap: 6px;
    color: var(--secondary-text);
    font-size: 13px;
  }

  label :global(.text-box) {
    font-size: 14px;
  }

  textarea {
    display: block;
    height: auto;
    min-height: 80px;
    padding: 9px 12px;
    line-height: 20px;
    resize: none;
    field-sizing: content;
  }
</style>
