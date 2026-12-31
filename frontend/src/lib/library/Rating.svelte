<script lang="ts">
  import Icon from "../ui/Icon.svelte";

  interface Props {
    value: number;
    /** The label is always there for VoiceOver. */
    showsLabel?: boolean;
    onchange: (value: number) => void;
  }

  let { value, showsLabel = true, onchange }: Props = $props();
  const group = $props.id();

  /** Space does nothing on a chosen radio button, so it needs its own way to remove the rating. */
  function handleKey(event: KeyboardEvent, stars: number) {
    if (event.key === " " && value === stars) {
      event.preventDefault();
      onchange(0);
    }
  }
</script>

<!-- A click on the same star removes the rating. The arrow keys also send a click. -->
<fieldset>
  <legend class={{ "visually-hidden": !showsLabel }}>Your rating</legend>
  {#each [1, 2, 3, 4, 5] as stars (stars)}
    <label>
      <input
        class="visually-hidden"
        type="radio"
        name={group}
        aria-label={stars === 1 ? "1 star" : `${stars} stars`}
        checked={value === stars}
        onclick={() => onchange(value === stars ? 0 : stars)}
        onkeydown={(event) => handleKey(event, stars)}
      />
      <Icon name="star" filled={stars <= value} />
    </label>
  {/each}
</fieldset>

<style>
  fieldset {
    margin: 0;
    padding: 0;
    border: 0;
  }

  legend {
    float: left;
    margin-right: 6px;
    padding: 0;
    color: var(--secondary-text);
    font-size: 13px;
    line-height: 40px;
  }

  label {
    position: relative;
    display: inline-grid;
    padding: 10px 12px;
    border-radius: 8px;
    color: var(--accent);
  }

  label:hover {
    transform: scale(1.15);
  }

  label:has(:focus-visible) {
    outline: 2px solid var(--accent);
    outline-offset: -4px;
  }

  label :global(svg) {
    width: 20px;
    height: 20px;
  }
</style>
