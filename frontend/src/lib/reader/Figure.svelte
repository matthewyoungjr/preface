<script lang="ts">
  import type { PageBlock } from "../api/reader";
  import PlainButton from "../ui/PlainButton.svelte";

  let { block, onenlarge }: { block: PageBlock; onenlarge: () => void } = $props();
</script>

<div class="figure" data-frame>
  <!-- Go has cleaned this HTML. -->
  <div data-block={block.number} data-kind="image">{@html block.html}</div>
  <span><PlainButton onclick={onenlarge}>Enlarge</PlainButton></span>
</div>

<style>
  span {
    margin-left: 4px;
    color: var(--accent);
    hyphens: none;
    -webkit-hyphens: none;
    white-space: nowrap;
  }
</style>
