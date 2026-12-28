<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements";

  interface Props extends HTMLInputAttributes {
    label: string;
    /** Called a moment after the last key. */
    onsearch: () => void;
  }

  let { label, value = $bindable(), onsearch, ...rest }: Props = $props();
  let field: HTMLInputElement;
  let timer: number | undefined;

  $effect(() => () => clearTimeout(timer));

  export function focus() {
    field.focus();
  }

  export function select() {
    field.select();
  }

  function handleInput() {
    clearTimeout(timer);
    timer = setTimeout(onsearch, 150);
  }
</script>

<input
  type="search"
  aria-label={label}
  placeholder={label}
  autocomplete="off"
  spellcheck="false"
  bind:value
  bind:this={field}
  oninput={handleInput}
  {...rest}
/>

<style>
  input {
    box-sizing: border-box;
    width: 100%;
    height: 40px;
    padding: 0 12px;
    border: 1px solid var(--line);
    border-radius: 9px;
    background: var(--panel);
    color: var(--ink);
    font: inherit;
    appearance: none;
  }

  /* The text cursor shows the focus. */
  input:focus-visible {
    outline: none;
  }

  input::placeholder {
    color: var(--secondary-text);
  }
</style>
