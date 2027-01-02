<script lang="ts">
  import Choice from "./Choice.svelte";
  import { changeSettings, settings } from "./settings.svelte";
</script>

<Choice
  name="Spacing"
  options={{ tight: "Tight", normal: "Normal", open: "Open" }}
  value={settings.spacing}
  onchange={(spacing) => changeSettings({ spacing })}
/>
