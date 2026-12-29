<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements";

  let { children, ...rest }: HTMLButtonAttributes = $props();
</script>

<button type="button" {...rest}>{@render children?.()}</button>

<style>
  button {
    --wails-draggable: no-drag;
    padding: 0;
    border-radius: 4px;
  }

  button:hover {
    color: var(--accent);
  }
</style>
