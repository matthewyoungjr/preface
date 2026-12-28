<script lang="ts">
  let { text }: { text: string } = $props();
</script>

<p role="status">{text}</p>

<style>
  p {
    position: absolute;
    z-index: 1;
    top: 0;
    left: 50%;
    width: max-content;
    max-width: calc(100% - 64px);
    padding: 10px 16px;
    border: 1px solid var(--line);
    border-radius: 10px;
    background: var(--panel);
    box-shadow: 0 4px 16px var(--shadow);
    font-size: 13px;
    transform: translateX(-50%);
    animation: fade-in var(--soft);
  }
</style>
