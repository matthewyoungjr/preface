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

<input
  class="text-box"
  type="text"
  aria-label={label}
  placeholder={label}
  autocomplete="off"
  spellcheck="false"
  bind:value
  bind:this={field}
  {...rest}
/>
