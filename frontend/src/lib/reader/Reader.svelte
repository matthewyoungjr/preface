<script lang="ts">
  import { openBook } from "../api/reader";
  import Button from "../ui/Button.svelte";
  import ReadingView from "./ReadingView.svelte";

  let { bookId, onclose }: { bookId: string; onclose: () => void } = $props();

  // The first layout must already use the book fonts, or the text would move.
  const fonts = ["19px Literata", "italic 19px Literata", "15px JetBrains Mono"];

  async function open(id: string) {
    const [book] = await Promise.all([openBook(id), ...fonts.map((font) => document.fonts.load(font))]);
    return book;
  }
</script>

{#await open(bookId) then book}
  <ReadingView {book} {onclose} />
{:catch}
  <div role="alert">
    <p>This book couldn't be opened.</p>
    <Button onclick={onclose}>Back to library</Button>
  </div>
{/await}

<style>
  div {
    padding: 92px;
  }
</style>
