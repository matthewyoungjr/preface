<script lang="ts">
  import Choice from "../ui/Choice.svelte";
  import { changeSettings, settings } from "../ui/settings.svelte";
  import SampleCode from "./SampleCode.svelte";
  import Toggle from "./Toggle.svelte";
  import "../reader/book-text.css";
</script>

<SampleCode />
<Toggle name="Colour code" checked={settings.colorCode} onchange={(colorCode) => changeSettings({ colorCode })} />
<Choice
  name="Long lines"
  options={{ scroll: "Scroll", wrap: "Wrap" }}
  value={settings.longLines}
  onchange={(longLines) => changeSettings({ longLines })}
/>
<Toggle name="Line numbers" checked={settings.lineNumbers} onchange={(lineNumbers) => changeSettings({ lineNumbers })} />
