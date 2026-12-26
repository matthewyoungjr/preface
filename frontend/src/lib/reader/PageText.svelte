<script lang="ts">
  import { untrack } from "svelte";
  import type { Word } from "../api/reader";
  import type { Size } from "./printed";

  interface Props {
    words: Word[];
    size: Size;
    /** The page calls this when its text is ready to mark. */
    ondraw: () => void;
  }

  let { words, size, ondraw }: Props = $props();

  $effect(() => {
    void words;
    untrack(ondraw);
  });

  // Any font will do, because each word is then made as wide as the printed one.
  const measure = document.createElement("canvas").getContext("2d")!;
  measure.font = "100px serif";

  function style({ text, left, top, width, height }: Word): string {
    const fontSize = height * size.height * 0.8;
    const natural = (measure.measureText(text).width / 100) * fontSize;
    const stretch = natural > 0 ? (width * size.width) / natural : 1;
    return (
      `left: ${left * size.width}px; top: ${top * size.height}px; height: ${height * size.height}px; ` +
      `font-size: ${fontSize}px; line-height: ${height * size.height}px; transform: scaleX(${stretch})`
    );
  }
</script>

<!-- This text is invisible. It lies on the page image, so that the reader can select, mark and copy the words. -->
<div class="page-text">
  {#each words as word (word)}
    <span data-block={word.block} data-start={word.start} style={style(word)}>{word.text}</span>
  {/each}
</div>

<style>
  div {
    position: absolute;
    inset: 0;
    color: transparent;
    font-family: serif;
  }

  span {
    position: absolute;
    overflow: clip;
    white-space: pre;
    transform-origin: 0 0;
    cursor: text;
  }

  span::selection {
    background: var(--selection);
  }
</style>
