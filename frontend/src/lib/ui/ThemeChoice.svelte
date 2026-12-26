<script lang="ts">
  import { changeSettings, settings } from "./settings.svelte";

  const group = $props.id();
  const themes = { system: "Match system", paper: "Paper", mist: "Mist", night: "Night" };
</script>

<fieldset>
  <legend class="visually-hidden">Theme</legend>
  {#each Object.entries(themes) as [theme, name] (theme)}
    <label data-theme={theme === "system" ? undefined : theme}>
      <input
        class="visually-hidden"
        type="radio"
        name={group}
        checked={settings.theme === theme}
        onchange={() => changeSettings({ theme })}
      />
      {name}
    </label>
  {/each}
</fieldset>

<style>
  fieldset {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(110px, 1fr));
    gap: 10px;
    margin: 0 0 6px;
    padding: 0;
    border: 0;
  }

  label {
    position: relative;
    border-radius: 9px;
    background: var(--background);
    box-shadow: 0 0 0 1px var(--line);
    color: var(--ink);
    font: 15px/58px var(--book-font);
    text-align: center;
  }

  label:has(:checked) {
    box-shadow: 0 0 0 2px var(--accent);
  }

  label:has(:focus-visible) {
    outline: 2px solid var(--accent);
    outline-offset: 4px;
  }
</style>
