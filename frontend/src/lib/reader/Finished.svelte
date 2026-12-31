<script lang="ts">
  import { untrack } from "svelte";
  import BookCover from "../library/BookCover.svelte";
  import { EditedDetails } from "../library/edited-details.svelte";
  import { library } from "../library/library.svelte";
  import LineField from "../library/LineField.svelte";
  import Rating from "../library/Rating.svelte";
  import { bookToContinue } from "../library/shelf";
  import Button from "../ui/Button.svelte";
  import TopBar from "../ui/TopBar.svelte";

  interface Props {
    bookId: string;
    highlightCount: number;
    /** False when Settings covers the screen. */
    active: boolean;
    /** Goes back to the last page. */
    onback: () => void;
    onopen: (bookId: string) => void;
    onlibrary: () => void;
    onnotebook: (bookId?: string) => void;
    onsettings: () => void;
  }

  let { bookId, highlightCount, active, onback, onopen, onlibrary, onnotebook, onsettings }: Props = $props();

  const edited = new EditedDetails(untrack(() => bookId));
  // The library can be older than the last book that the reader finished.
  const loading = Promise.all([edited.load(), library.load()]);
  const book = $derived(library.books.find(({ id }) => id === bookId));
  const next = $derived(bookToContinue(library.books, bookId));

  /** A key that turned the last page must not press a button here. */
  const takeFocus = (heading: HTMLElement) => heading.focus();

  /** The field handles its own Escape first. */
  function handleKey(event: KeyboardEvent) {
    if (event.key === "Escape" && active && !event.defaultPrevented) {
      event.preventDefault();
      onback();
    }
  }
</script>

<svelte:window onkeydown={handleKey} />

<div class="finished">
  <TopBar current="library" {onlibrary} onnotebook={() => onnotebook()} {onsettings} />
  {#await loading then}
    <main>
      {#if book}
        <div class="cover"><BookCover {book} /></div>
      {/if}
      <div class="details">
        <h1 tabindex="-1" {@attach takeFocus}>You finished it</h1>
        {#if highlightCount > 0}
          <p>{highlightCount === 1 ? "1 highlight" : `${highlightCount} highlights`}</p>
        {/if}
        {#if edited.info}
          <div class="rating">
            <Rating value={edited.info.details.rating} showsLabel={false} onchange={(rating) => edited.change({ rating })} />
          </div>
          <LineField {edited} />
        {/if}
        {#if edited.problem}
          <p class="problem" role="alert">{edited.problem}</p>
        {/if}
        <div class="actions">
          {#if next}
            <Button look="primary" title="Back to {next.title}" onclick={() => onopen(next.id)}>Back to {next.title}</Button>
          {:else}
            <Button look="primary" onclick={onlibrary}>Back to library</Button>
          {/if}
          {#if highlightCount > 0}
            <Button onclick={() => onnotebook(bookId)}>See my highlights</Button>
          {/if}
        </div>
      </div>
    </main>
  {/await}
</div>

<style>
  .finished {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
  }

  main {
    display: flex;
    flex: 1;
    align-items: flex-start;
    justify-content: center;
    gap: 72px;
    overflow-y: auto;
    padding: 60px 32px 48px;
    animation: fade-in var(--soft);
  }

  .cover {
    flex: none;
    width: 240px;
  }

  .details {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(0, 1fr);
    gap: 20px;
    min-width: 0;
    max-width: 548px;
  }

  h1 {
    font: 400 40px/1.3 var(--book-font);
  }

  h1:focus {
    outline: none;
  }

  /* The first star starts at the edge of the text. */
  .rating {
    margin-left: -12px;
  }

  .problem {
    color: var(--danger);
  }

  .actions {
    display: flex;
    align-items: center;
    gap: 20px;
    white-space: nowrap;
  }

  /* A long title ends with "…". Screen readers still get all of it. */
  .actions > :global(.primary) {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .actions > :global(:not(.primary)) {
    flex: none;
  }

  @media (max-width: 900px) {
    main {
      gap: 32px;
    }

    .cover {
      width: 160px;
    }
  }
</style>
