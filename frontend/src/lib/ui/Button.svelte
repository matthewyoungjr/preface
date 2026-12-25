<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements";

  interface Props extends HTMLButtonAttributes {
    look?: "text" | "primary" | "danger-text" | "danger";
  }

  let { look = "text", children, ...rest }: Props = $props();
</script>

<button type="button" {...rest} class={look}>{@render children?.()}</button>

<style>
  button {
    padding: 4px 0;
    border: 0;
    border-radius: 4px;
    background: none;
    color: var(--accent);
    font: inherit;
    font-size: 13px;
    font-weight: 500;
    cursor: default;
  }

  button:hover {
    text-decoration: underline;
  }

  .danger-text {
    color: var(--danger);
  }

  .primary,
  .danger {
    padding: 12px 18px;
    border-radius: 11px;
    background: var(--accent);
    color: var(--on-colour);
  }

  .danger {
    background: var(--danger);
  }
</style>
