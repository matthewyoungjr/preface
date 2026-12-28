<script lang="ts">
  import Choice from "../ui/Choice.svelte";
  import { changeSettings, settings } from "../ui/settings.svelte";
  import TextSize from "../ui/TextSize.svelte";
  import ThemeChoice from "../ui/ThemeChoice.svelte";

  interface Props {
    /** The layouts of this book, "book" or "printed". */
    layouts: string[];
    layout: string;
    hasCode: boolean;
    onlayout: (layout: string) => void;
  }

  let { layouts, layout, hasCode, onlayout }: Props = $props();
  let panel: HTMLElement;

  $effect(() => panel.querySelector<HTMLElement>("input:checked")?.focus());
</script>

<div class="panel" role="dialog" aria-label="Text and theme" bind:this={panel}>
  <ThemeChoice />
  {#if layouts.length > 1}
    <Choice name="Layout" options={{ book: "Book", printed: "As printed" }} value={layout} onchange={onlayout} />
  {/if}
  {#if layout === "book"}
    <TextSize />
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
    animation: rise-in var(--quick);
  }
</style>
