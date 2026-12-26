<script lang="ts">
  import { wordsPerMinute } from "../reader/chapters";
  import { changeSettings, settings } from "../ui/settings.svelte";
  import Toggle from "./Toggle.svelte";
</script>

<Toggle
  name="Open the last book at start"
  hint="Skips the library"
  checked={settings.openLastBook}
  onchange={(openLastBook) => changeSettings({ openLastBook })}
/>
<Toggle
  name="Hide controls when turning pages"
  hint="They return when you move the pointer"
  checked={settings.hideControls}
  onchange={(hideControls) => changeSettings({ hideControls })}
/>
<Toggle
  name="Show minutes left"
  hint="An estimate, at {wordsPerMinute} words a minute"
  checked={settings.showMinutesLeft}
  onchange={(showMinutesLeft) => changeSettings({ showMinutesLeft })}
/>
<Toggle
  name="Reading ruler"
  hint="Dims all lines but three. It does not show on printed pages"
  checked={settings.readingRuler}
  onchange={(readingRuler) => changeSettings({ readingRuler })}
/>
