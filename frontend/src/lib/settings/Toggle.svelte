<script lang="ts">
  interface Props {
    name: string;
    hint?: string;
    checked: boolean;
    onchange: (checked: boolean) => void;
  }

  let { name, hint, checked, onchange }: Props = $props();
  const id = $props.id();
</script>

<label class="row">
  <span>
    {name}
    {#if hint}
      <span class="hint" id={id}>{hint}</span>
    {/if}
  </span>
  <input
    type="checkbox"
    aria-label={name}
    aria-describedby={hint ? id : undefined}
    {checked}
    onchange={(event) => onchange(event.currentTarget.checked)}
  />
</label>

<style>
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
    padding: 12px 0;
  }

  .hint {
    display: block;
    color: var(--secondary-text);
  }

  input {
    flex: none;
    width: 18px;
    height: 18px;
    margin: 0 2px 0 0;
    accent-color: var(--accent);
  }
</style>
