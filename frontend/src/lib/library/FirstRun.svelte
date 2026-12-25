<script lang="ts">
  import DropArea from "./DropArea.svelte";

  let { onchoose }: { onchoose: () => void } = $props();
</script>

<div>
  <h1>Bring your first book</h1>
  <DropArea label="Drop a file here, or choose one" hint="EPUB or PDF. Everything stays on this Mac." {onchoose} />
</div>

<style>
  div {
    max-width: 760px;
    margin: 0 auto;
  }

  h1 {
    margin-bottom: 20px;
    font: 400 42px/1.3 var(--book-font);
  }
</style>
