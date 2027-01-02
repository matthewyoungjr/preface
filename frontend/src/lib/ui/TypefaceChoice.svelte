<script lang="ts">
  import Choice from "./Choice.svelte";
  import { changeSettings, settings } from "./settings.svelte";
</script>

<Choice
  name="Typeface"
  options={{ serif: "Serif", sans: "Sans" }}
  value={settings.typeface}
  onchange={(typeface) => changeSettings({ typeface })}
/>
