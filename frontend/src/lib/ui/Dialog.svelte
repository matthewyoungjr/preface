<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    title: string;
    /** What went wrong, or an empty text. */
    problem?: string;
    onclose: () => void;
    children: Snippet;
    actions: Snippet;
  }

  let { title, problem, onclose, children, actions }: Props = $props();
  let dialog: HTMLDialogElement;
  const titleId = $props.id();

  export function close() {
    dialog.close();
  }

  // A modal dialog keeps the focus inside, closes on Escape and then returns the focus.
  $effect(() => dialog.showModal());
</script>

<dialog bind:this={dialog} {onclose} aria-labelledby={titleId}>
  <h2 id={titleId}>{title}</h2>
  {@render children()}
  {#if problem}
    <p role="alert">{problem}</p>
  {/if}
  <div>{@render actions()}</div>
</dialog>

<style>
  dialog {
    width: 400px;
    padding: 24px;
    border: 0;
    border-radius: 16px;
    background: var(--panel);
    color: var(--ink);
    box-shadow: 0 12px 48px var(--shadow);
    animation: rise-in var(--soft);
  }

  dialog::backdrop {
    background: var(--backdrop);
    animation: fade-in var(--soft);
  }

  h2 {
    margin-bottom: 6px;
    font: 400 24px/1.3 var(--book-font);
    overflow-wrap: anywhere;
  }

  p {
    margin-top: 12px;
    color: var(--danger);
  }

  div {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 20px;
    margin-top: 24px;
  }
</style>
