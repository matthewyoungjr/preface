<script lang="ts">
  import { changeSettings, changeTextSize, settings } from "../ui/settings.svelte";
  import Choice from "./Choice.svelte";

  interface Props {
    /** The layouts of this book, "book" or "printed". */
    layouts: string[];
    layout: string;
    hasCode: boolean;
    onlayout: (layout: string) => void;
  }

  let { layouts, layout, hasCode, onlayout }: Props = $props();
  let panel: HTMLElement;

  const themes = { paper: "Paper", mist: "Mist", night: "Night" };

  $effect(() => panel.querySelector<HTMLElement>("input:checked")?.focus());
</script>

<div class="panel" role="dialog" aria-label="Text and theme" bind:this={panel}>
  <fieldset class="themes">
    <legend class="visually-hidden">Theme</legend>
    {#each Object.entries(themes) as [theme, name] (theme)}
      <label data-theme={theme}>
        <input
          class="visually-hidden"
          type="radio"
          name="theme"
          checked={settings.theme === theme}
          onchange={() => changeSettings({ theme })}
        />
        {name}
      </label>
    {/each}
  </fieldset>
  {#if layouts.length > 1}
    <Choice name="Layout" options={{ book: "Book", printed: "As printed" }} value={layout} onchange={onlayout} />
  {/if}
  {#if layout === "book"}
    <div class="size" role="group" aria-label="Size">
      <span>Size</span>
      <button type="button" class="smaller" aria-label="Smaller text" onclick={() => changeTextSize(-1)}>A</button>
      <output aria-label="Text size">{settings.textSize}</output>
      <button type="button" class="larger" aria-label="Larger text" onclick={() => changeTextSize(1)}>A</button>
    </div>
    <Choice
      name="Typeface"
      options={{ serif: "Serif", sans: "Sans" }}
      value={settings.typeface}
      onchange={(typeface) => changeSettings({ typeface })}
    />
    <Choice
      name="Spacing"
      options={{ tight: "Tight", normal: "Normal", open: "Open" }}
      value={settings.spacing}
      onchange={(spacing) => changeSettings({ spacing })}
    />
  {/if}
  <Choice
    name="Pages"
    options={{ 1: "One", 2: "Two" }}
    value={String(settings.pages)}
    onchange={(pages) => changeSettings({ pages: Number(pages) })}
  />
  {#if layout === "book"}
    <Choice
      name="Reading ruler"
      options={{ off: "Off", on: "On" }}
      value={settings.readingRuler ? "on" : "off"}
      onchange={(choice) => changeSettings({ readingRuler: choice === "on" })}
    />
  {/if}
  {#if layout === "book" && hasCode}
    <Choice
      name="Long code lines"
      options={{ scroll: "Scroll", wrap: "Wrap" }}
      value={settings.longLines}
      onchange={(longLines) => changeSettings({ longLines })}
    />
    <Choice
      name="Line numbers"
      options={{ off: "Off", on: "On" }}
      value={settings.lineNumbers ? "on" : "off"}
      onchange={(choice) => changeSettings({ lineNumbers: choice === "on" })}
    />
  {/if}
</div>

<style>
  .panel {
    position: absolute;
    z-index: 1;
    top: 56px;
    right: 16px;
    width: 290px;
    padding: 16px 16px 10px;
    border-radius: 16px;
    background: var(--panel);
    box-shadow:
      0 0 0 1px var(--line),
      0 12px 48px var(--shadow);
    font-size: 13px;
  }

  .themes {
    display: flex;
    gap: 10px;
    margin: 0 0 6px;
    padding: 0;
    border: 0;
  }

  label {
    position: relative;
    flex: 1;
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

  .size {
    display: flex;
    align-items: center;
    height: 50px;
  }

  .size span {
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
