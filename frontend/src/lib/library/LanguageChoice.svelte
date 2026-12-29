<script lang="ts">
  import Icon from "../ui/Icon.svelte";
  import { languageName, languages } from "./languages";

  interface Props {
    /** Empty for the language of the book. */
    value: string;
    /** The language that the book gives. It can be empty. */
    ofBook: string;
    onchange: (value: string) => void;
  }

  let { value, ofBook, onchange }: Props = $props();
</script>

<label>
  Language
  <div>
    <select {value} onchange={(event) => onchange(event.currentTarget.value)}>
      <option value="">{ofBook ? `${languageName(ofBook)}, from the book` : "Not known"}</option>
      {#each languages as { tag, name } (tag)}
        <option value={tag}>{name}</option>
      {/each}
    </select>
    <span><Icon name="down" /></span>
  </div>
</label>

<style>
  label {
    display: grid;
    gap: 6px;
    color: var(--secondary-text);
    font-size: 13px;
  }

  div {
    position: relative;
  }

  select {
    width: 100%;
    height: 40px;
    padding: 0 36px 0 12px;
    border: 1px solid var(--line);
    border-radius: 9px;
    background: var(--panel);
    color: var(--ink);
    font: inherit;
    font-size: 14px;
    text-overflow: ellipsis;
    appearance: none;
  }

  span {
    position: absolute;
    top: 12px;
    right: 12px;
    pointer-events: none;
  }
</style>
