<script lang="ts">
  const paths = {
    back: "M10 3 5 8l5 5",
    forward: "m6 3 5 5-5 5",
    contents: "M2 4h12M2 8h12M2 12h8",
    search: "M11.1 7.1a4 4 0 1 1-8 0a4 4 0 0 1 8 0M10 10l3.4 3.4",
    more: "M2.5 8a.5.5 0 1 0 1 0a.5.5 0 1 0-1 0M7.5 8a.5.5 0 1 0 1 0a.5.5 0 1 0-1 0M12.5 8a.5.5 0 1 0 1 0a.5.5 0 1 0-1 0",
    down: "m4 6 4 4 4-4",
    star: "M8 1.8l1.9 3.9 4.3.6-3.1 3 .7 4.3L8 11.6l-3.8 2 .7-4.3-3.1-3 4.3-.6z",
    bookmark: "M4.4 2.4h7.2v11.2L8 10.9l-3.6 2.7z",
  };

  let { name, filled = false }: { name: keyof typeof paths; filled?: boolean } = $props();
</script>

<svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path class={{ filled }} d={paths[name]} /></svg>

<style>
  path {
    fill: none;
    stroke: currentColor;
    stroke-width: 1.4;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .filled {
    fill: currentColor;
  }
</style>
