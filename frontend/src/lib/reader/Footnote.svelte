<script lang="ts">
  import PlainButton from "../ui/PlainButton.svelte";
  import Popup from "../ui/Popup.svelte";
  import Links from "./Links.svelte";

  interface Props {
    html: string;
    anchor: DOMRect;
    onlink: (href: string) => void;
    onclose: () => void;
  }

  let { html, anchor, onlink, onclose }: Props = $props();
  let note: HTMLElement;

  $effect(() => note.focus());
</script>

<Popup label="Note" {anchor}>
  <Links {onlink}>
    <!-- Go has cleaned this HTML. The focus lets VoiceOver read the note, and the arrow keys scroll it. -->
    <div class="note" tabindex="-1" bind:this={note}>{@html html}</div>
  </Links>
  <footer><PlainButton onclick={onclose}>Close</PlainButton></footer>
</Popup>

<style>
  .note {
    overflow-y: auto;
    max-height: 40vh;
    padding: 16px 18px 0;
    outline: none;
    font: 16px/25px var(--book-font);
    overflow-wrap: anywhere;
  }

  .note :global(p + p) {
    margin-top: 0.5em;
  }

  .note :global(a) {
    color: var(--accent);
    text-decoration-thickness: 1px;
    text-underline-offset: 3px;
  }

  .note :global(img) {
    max-width: 100%;
    vertical-align: middle;
  }

  .note :global(:is(code, kbd, samp)) {
    font: 0.8em var(--code-font);
  }

  footer {
    display: flex;
    justify-content: flex-end;
    padding: 12px 28px 18px;
  }
</style>
