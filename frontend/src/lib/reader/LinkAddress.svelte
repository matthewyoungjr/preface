<script lang="ts">
  let { address }: { address: string } = $props();
</script>

<p>{address}</p>

<style>
  p {
    position: fixed;
    z-index: 2;
    bottom: 60px;
    left: 32px;
    max-width: calc(100% - 64px);
    padding: 6px 10px;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--panel);
    color: var(--ink);
    font-size: 13px;
    overflow-wrap: anywhere;
    pointer-events: none;
  }
</style>
