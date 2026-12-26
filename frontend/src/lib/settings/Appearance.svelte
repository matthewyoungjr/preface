<script lang="ts">
  import Choice from "../ui/Choice.svelte";
  import { changeSettings, settings } from "../ui/settings.svelte";
  import TextSize from "../ui/TextSize.svelte";
  import ThemeChoice from "../ui/ThemeChoice.svelte";
  import Sample from "./Sample.svelte";
</script>

<ThemeChoice />
<Sample />
<Choice
  name="Typeface"
  options={{ serif: "Serif", sans: "Sans" }}
  value={settings.typeface}
  onchange={(typeface) => changeSettings({ typeface })}
/>
<TextSize />
<Choice
  name="Spacing"
  options={{ tight: "Tight", normal: "Normal", open: "Open" }}
  value={settings.spacing}
  onchange={(spacing) => changeSettings({ spacing })}
/>
<Choice
  name="Pages"
  options={{ 1: "One", 2: "Two" }}
  value={String(settings.pages)}
  onchange={(pages) => changeSettings({ pages: Number(pages) })}
/>
