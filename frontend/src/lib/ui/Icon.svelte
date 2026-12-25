<script lang="ts">
  const paths = {
    back: "M10 3 5 8l5 5",
    forward: "m6 3 5 5-5 5",
    contents: "M2 4h12M2 8h12M2 12h8",
  };

  let { name }: { name: keyof typeof paths } = $props();
</script>

<svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d={paths[name]} /></svg>

<style>
  path {
    fill: none;
    stroke: currentColor;
    stroke-width: 1.4;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
</style>
