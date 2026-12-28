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
    color: color-mix(in srgb, var(--accent) 60%, var(--ink));
  }

  .danger-text {
    color: var(--danger);
  }

  .danger-text:hover {
    color: color-mix(in srgb, var(--danger) 60%, var(--ink));
  }

  .primary,
  .danger {
    padding: 12px 18px;
    border-radius: 11px;
    background: var(--accent);
    color: var(--on-colour);
  }

  .primary:active,
  .danger:active {
    transform: scale(0.97);
  }

  .primary:hover,
  .danger:hover {
    background: color-mix(in srgb, var(--accent) 85%, var(--ink));
    color: var(--on-colour);
  }

  .danger {
    background: var(--danger);
  }

  .danger:hover {
    background: color-mix(in srgb, var(--danger) 85%, var(--ink));
  }
</style>
