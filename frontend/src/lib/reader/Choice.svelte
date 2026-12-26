<script lang="ts">
  interface Props {
    name: string;
    /** The label of each value. */
    options: Record<string, string>;
    value: string;
    onchange: (value: string) => void;
  }

  let { name, options, value, onchange }: Props = $props();
</script>

<!-- Radio buttons give the arrow keys and VoiceOver their usual behaviour. -->
<div class="row" role="radiogroup" aria-label={name}>
  <span class="name">{name}</span>
  {#each Object.entries(options) as [option, label] (option)}
    <label>
      <input class="visually-hidden" type="radio" {name} checked={option === value} onchange={() => onchange(option)} />
      {label}
    </label>
  {/each}
</div>

<style>
  .row {
    display: flex;
    align-items: center;
    height: 50px;
  }

  .name {
    margin-right: auto;
  }

  label {
    position: relative;
    padding: 9px 12px;
    border-radius: 8px;
    color: var(--secondary-text);
    line-height: 18px;
  }

  label:hover {
    color: var(--ink);
  }

  label:has(:checked) {
    background: var(--line);
    color: var(--ink);
  }

  label:has(:focus-visible) {
    outline: 2px solid var(--accent);
    outline-offset: 1px;
  }
</style>
