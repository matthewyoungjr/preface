<script lang="ts">
  import { closeBook, openBook } from "../api/reader";
  import Button from "../ui/Button.svelte";
  import ReadingView from "./ReadingView.svelte";

  interface Props {
    bookId: string;
    /** Opens the book at this highlight instead of the saved place. */
    highlightId?: string;
    /** False when Settings covers the reader. */
    active: boolean;
    onclose: () => void;
    onopen: (bookId: string) => void;
    /** Shows the highlights of one book, or of all. */
    onnotebook: (bookId?: string) => void;
    onsettings: () => void;
  }

  let { bookId, highlightId, active, onclose, onopen, onnotebook, onsettings }: Props = $props();

  // The first layout must already use the book fonts, or the text would move.
  const sans = ["", "italic ", "bold "].map((style) => `${style}19px Atkinson Hyperlegible`);
  const fonts = ["19px Literata", "italic 19px Literata", "15px JetBrains Mono", ...sans];

  async function open(id: string) {
    const [book] = await Promise.all([openBook(id), ...fonts.map((font) => document.fonts.load(font))]);
    return book;
  }

  $effect(() => {
    const id = bookId;
    return () => closeBook(id);
  });
</script>

{#await open(bookId)}
  <p class="wait" role="status">Preparing this book…</p>
{:then book}
  <ReadingView {book} {highlightId} {active} {onclose} {onopen} {onnotebook} {onsettings} />
{:catch}
  <div role="alert">
    <p>This book couldn't be opened.</p>
    <Button onclick={onclose}>Back to library</Button>
  </div>
{/await}

<style>
  /* Most books open at once. A book that Go is just replacing takes longer. */
  .wait {
    padding: 92px;
    color: var(--secondary-text);
    animation: appear 0s 600ms both;
  }

  @keyframes appear {
    from {
      visibility: hidden;
    }
  }

  div {
    padding: 92px;
  }
</style>
