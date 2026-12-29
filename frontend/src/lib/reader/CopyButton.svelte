<script lang="ts">
  import { copyText } from "../api/reader";
  import PlainButton from "../ui/PlainButton.svelte";

  let { text }: { text: () => string } = $props();

  const messageTime = 1500;
  let message = $state("");
  let timer = 0;

  async function copy() {
    try {
      await copyText(text());
      message = "Copied";
    } catch (error) {
      console.error("copy code", error);
      message = "Couldn’t copy";
    }
    clearTimeout(timer);
    timer = window.setTimeout(() => (message = ""), messageTime);
  }
</script>

<PlainButton onclick={copy}>{message || "Copy"}</PlainButton>
<span class="visually-hidden" role="status">{message}</span>
