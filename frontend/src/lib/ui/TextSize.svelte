<script lang="ts">
  import { changeTextSize, settings } from "./settings.svelte";
</script>

<div class="row" role="group" aria-label="Size">
  <span>Size</span>
  <button type="button" class="smaller" aria-label="Smaller text" onclick={() => changeTextSize(-1)}>A</button>
  <output aria-label="Text size">{settings.textSize}</output>
  <button type="button" class="larger" aria-label="Larger text" onclick={() => changeTextSize(1)}>A</button>
</div>

<style>
  .row {
    display: flex;
    align-items: center;
    height: 50px;
  }

  span {
    margin-right: auto;
  }

  output {
    width: 32px;
    color: var(--secondary-text);
    font-variant-numeric: tabular-nums;
    text-align: center;
  }

  button {
    width: 36px;
    height: 36px;
    padding: 0;
    border: 0;
    border-radius: 8px;
    background: none;
    color: var(--ink);
    font-family: var(--book-font);
    cursor: default;
  }

  button:hover {
    background: var(--line);
  }

  .smaller {
    font-size: 13px;
  }

  .larger {
    font-size: 21px;
  }
</style>
