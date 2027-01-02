<script lang="ts">
  import Choice from "./Choice.svelte";
  import { changeSettings, settings } from "./settings.svelte";
</script>

<Choice
  name="Pages"
  options={{ 1: "One", 2: "Two" }}
  value={String(settings.pages)}
  onchange={(pages) => changeSettings({ pages: Number(pages) })}
/>
