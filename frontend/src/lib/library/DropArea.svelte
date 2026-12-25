<script lang="ts">
  interface Props {
    label: string;
    hint: string;
    onchoose: () => void;
  }

  let { label, hint, onchoose }: Props = $props();
</script>

<button type="button" onclick={onchoose}>
  <span class="label">{label}</span>
  <span class="hint">{hint}</span>
</button>

<style>
  button {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    width: 100%;
    height: 184px;
    border: 1px dashed var(--secondary-text);
    border-radius: 16px;
    background: none;
    color: var(--ink);
    font: inherit;
    cursor: default;
  }

  button:hover,
  :global(.file-drop-target-active) button {
    border-color: var(--accent);
    background: var(--panel);
  }

  .label {
    font: 22px/1.3 var(--book-font);
  }

  .hint {
    color: var(--secondary-text);
  }
</style>
