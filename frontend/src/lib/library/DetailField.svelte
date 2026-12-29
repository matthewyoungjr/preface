<script lang="ts">
  import TextField from "../ui/TextField.svelte";

  interface Props {
    label: string;
    value: string;
    /** An empty text brings back the old one. */
    required?: boolean;
    /** Called with a changed text when the reader leaves the field or presses Enter. */
    onsave: (value: string) => void;
    /** Called with each text that is not saved yet. */
    onwrite: (value: string) => void;
  }

  let { label, value, required = false, onsave, onwrite }: Props = $props();
  let text = $state("");

  $effect.pre(() => {
    text = value;
  });

  // The screen can close while the reader writes. During the removal the state can be old, so the save comes right after it.
  $effect(() => () => queueMicrotask(save));

  function save() {
    text = text.trim() || (required ? value : "");
    if (text !== value) {
      onsave(text);
    }
  }

  /** Escape leaves the field, so the next Escape can leave the screen. */
  function handleKey(event: KeyboardEvent & { currentTarget: HTMLInputElement }) {
    if (event.isComposing) {
      return;
    }
    if (event.key === "Enter") {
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
  <TextField
    {label}
    {required}
    placeholder=""
    maxlength={500}
    bind:value={text}
    oninput={(event) => onwrite(event.currentTarget.value)}
    onblur={save}
    onkeydown={handleKey}
  />
</label>

<style>
  label {
    display: grid;
    gap: 6px;
    color: var(--secondary-text);
    font-size: 13px;
  }

  label :global(input) {
    font-size: 14px;
  }
</style>
