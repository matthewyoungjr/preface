<script lang="ts">
  import DropArea from "./DropArea.svelte";
  import ImportList from "./ImportList.svelte";
  import { imports } from "./imports.svelte";

  let { onchoose, onopen }: { onchoose: () => void; onopen: (id: string) => void } = $props();
</script>

<h1>Add books</h1>
<DropArea label="Drop files here, or choose them" hint="EPUB or PDF" {onchoose} />
{#if imports.rows.length > 0}
  <ImportList rows={imports.rows} {onopen} />
{/if}

<style>
  h1 {
    margin-bottom: 16px;
    font: 400 34px/1.3 var(--book-font);
  }
</style>
