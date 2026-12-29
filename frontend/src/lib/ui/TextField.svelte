<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements";

  interface Props extends HTMLInputAttributes {
    label: string;
  }

  let { label, value = $bindable(), ...rest }: Props = $props();
  let field: HTMLInputElement;

  export function select() {
    field.select();
  }
</script>

<input type="text" aria-label={label} placeholder={label} autocomplete="off" spellcheck="false" bind:value bind:this={field} {...rest} />

<style>
  input {
    width: 100%;
    height: 40px;
    padding: 0 12px;
    border: 1px solid var(--line);
    border-radius: 9px;
    background: var(--panel);
    color: var(--ink);
    font: inherit;
  }

  /* The text cursor shows the focus. */
  input:focus-visible {
    outline: none;
  }

  input::placeholder {
    color: var(--secondary-text);
  }
</style>
