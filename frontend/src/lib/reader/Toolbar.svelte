<script lang="ts">
  import Icon from "../ui/Icon.svelte";

  interface Props {
    faded: boolean;
    contentsOpen: boolean;
    onfocus: () => void;
    oncontents: () => void;
    onclose: () => void;
  }

  let { faded, contentsOpen, onfocus, oncontents, onclose }: Props = $props();
  let contentsButton: HTMLButtonElement;

  export function focusContents() {
    contentsButton.focus();
  }
</script>

<header class={{ faded }} onfocusin={onfocus}>
  <button type="button" onclick={onclose}><Icon name="back" />Library</button>
  <button type="button" aria-label="Contents" aria-expanded={contentsOpen} bind:this={contentsButton} onclick={oncontents}>
    <Icon name="contents" />
  </button>
</header>

<style>
  header {
    --wails-draggable: drag;
    display: flex;
    flex: none;
    align-items: center;
    gap: 16px;
    height: 56px;
    padding-left: 92px;
    transition: opacity 200ms;
  }

  .faded {
    opacity: 0;
  }

  @media (prefers-reduced-motion: reduce) {
    header {
      transition: none;
    }
  }

  button {
    --wails-draggable: no-drag;
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px;
    border: 0;
    border-radius: 6px;
    background: none;
    color: var(--secondary-text);
    font: inherit;
    font-size: 13px;
    cursor: default;
  }

  button:hover {
    color: var(--ink);
  }

  button[aria-expanded="true"] {
    color: var(--accent);
  }
</style>
