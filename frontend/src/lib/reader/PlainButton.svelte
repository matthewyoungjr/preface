<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements";

  let { children, ...rest }: HTMLButtonAttributes = $props();
</script>

<button type="button" {...rest}>{@render children?.()}</button>

<style>
  button {
    --wails-draggable: no-drag;
    padding: 0;
    border: 0;
    border-radius: 4px;
    background: none;
    color: inherit;
    font: inherit;
    cursor: default;
  }

  button:hover {
    color: var(--ink);
    text-decoration: underline;
  }
</style>
