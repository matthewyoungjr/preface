<script lang="ts">
  import DetailField from "./DetailField.svelte";
  import type { EditedDetails } from "./edited-details.svelte";

  let { edited }: { edited: EditedDetails } = $props();
</script>

<DetailField
  label="A line to remember it by"
  value={edited.info?.details.line ?? ""}
  wraps
  onsave={(line) => edited.change({ line })}
  onwrite={(line) => edited.keep({ line })}
/>
