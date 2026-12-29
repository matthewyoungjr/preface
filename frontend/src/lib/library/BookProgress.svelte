<script lang="ts">
  import type { BookSummary, Status } from "../api/library";
  import Button from "../ui/Button.svelte";
  import { marksFor, percentRead, progressText, timeLeftText } from "./shelf";

  interface Props {
    book: BookSummary;
    /** The length of the text, or 0 when it is not known. */
    charCount: number;
    onmark: (status: Status) => void;
  }

  let { book, charCount, onmark }: Props = $props();
</script>

<div class="bar"><div style:width="{percentRead(book)}%"></div></div>
<div class="progress">
  <span>{progressText(book)}{book.status === "reading" ? " read" : ""}</span>
  {#each marksFor(book.status) as { status, name } (status)}
    <Button onclick={() => onmark(status as Status)}>{name}</Button>
  {/each}
  <span class="time-left">{timeLeftText(book, charCount)}</span>
</div>

<style>
  .bar {
    height: 3px;
    border-radius: 2px;
    background: var(--line);
  }

  .bar div {
    height: 100%;
    border-radius: 2px;
    background: var(--accent);
  }

  .progress {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px 20px;
    margin-top: -20px;
    color: var(--secondary-text);
    font-size: 13px;
  }

  .time-left {
    margin-left: auto;
  }
</style>
