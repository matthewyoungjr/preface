<script lang="ts">
  import { untrack } from "svelte";
  import { chooseImage, getBookInfo, keepDetails, type BookInfo, type BookSummary, type Details, type Status } from "../api/library";
  import Button from "../ui/Button.svelte";
  import Icon from "../ui/Icon.svelte";
  import BookCover from "./BookCover.svelte";
  import CollectionChoice from "./CollectionChoice.svelte";
  import DetailField from "./DetailField.svelte";
  import LanguageChoice from "./LanguageChoice.svelte";
  import { library } from "./library.svelte";
  import Rating from "./Rating.svelte";
  import RemoveBook from "./RemoveBook.svelte";
  import { marksFor, percentRead, progressText, timeLeftText } from "./shelf";

  interface Props {
    id: string;
    /** False when Settings covers the screen. */
    active: boolean;
    onopen: (id: string) => void;
    onclose: () => void;
  }

  let { id, active, onopen, onclose }: Props = $props();

  const notSaved = "This change couldn’t be saved. Try again.";

  // A removed book stays on screen until the dialog has closed.
  let book = $state.raw<BookSummary>();
  let info = $state.raw<BookInfo>();
  let problem = $state("");
  let removing = $state(false);

  // One save at a time, so the last change also arrives last.
  let saving = Promise.resolve();

  $effect.pre(() => {
    book = library.books.find((b) => b.id === id) ?? untrack(() => book);
  });
  $effect(() => void load());

  async function load() {
    try {
      info = await getBookInfo(id);
    } catch (error) {
      console.error("load book details", error);
      problem = "The details of this book couldn’t be loaded. Go back and try again.";
    }
  }

  async function tryTo(change: Promise<void>, message = notSaved) {
    problem = "";
    try {
      await change;
    } catch (error) {
      console.error("change book details", error);
      problem = message;
      await load();
    }
  }

  function change(changed: Partial<Details>) {
    const details = { ...info!.details, ...changed };
    // The id can change before an earlier save ends.
    const bookId = id;
    info = { ...info!, details };
    saving = saving.then(() => tryTo(library.saveDetails(bookId, details)));
  }

  function keep(unfinished: Partial<Details>) {
    keepDetails(id, { ...info!.details, ...unfinished });
  }

  async function changeCover() {
    const path = await chooseImage();
    if (path) {
      await tryTo(library.setCover(id, path), "This image can’t be a cover. Choose a PNG or JPEG file of up to 20 MB.");
      await load();
    }
  }

  async function useOriginalCover() {
    await tryTo(library.setCover(id));
    await load();
  }

  function closeRemove() {
    removing = false;
    if (!library.books.some((b) => b.id === id)) {
      onclose();
    }
  }

  /** A field handles its own Escape first, and so does the dialog. */
  function handleKey(event: KeyboardEvent) {
    if (event.key === "Escape" && active && !removing && !event.defaultPrevented) {
      event.preventDefault();
      onclose();
    }
  }
</script>

<svelte:window onkeydown={handleKey} />

<div class="back"><Button onclick={onclose}><Icon name="back" />Library</Button></div>
{#if book}
  <div class="columns">
    <div class="cover">
      <BookCover {book} />
      <div class="cover-actions">
        <Button onclick={changeCover}>Change cover</Button>
        {#if info?.hasOwnCover}
          <Button onclick={useOriginalCover}>Use original cover</Button>
        {/if}
      </div>
    </div>
    <div class="details">
      <h1>{book.title}</h1>
      <p class="author">{book.author}</p>
      <div class="bar"><div style:width="{percentRead(book)}%"></div></div>
      <div class="progress">
        <span>{progressText(book)}{book.status === "reading" ? " read" : ""}</span>
        {#each marksFor(book.status) as { status, name } (status)}
          <Button onclick={() => tryTo(library.setStatus(id, status as Status))}>{name}</Button>
        {/each}
        <span class="time-left">{timeLeftText(book, info?.charCount ?? 0)}</span>
      </div>
      {#if info}
        <div class="fields">
          <DetailField
            label="Title"
            value={info.details.title}
            required
            onsave={(title) => change({ title })}
            onwrite={(title) => keep({ title })}
          />
          <DetailField
            label="Author"
            value={info.details.author}
            onsave={(author) => change({ author })}
            onwrite={(author) => keep({ author })}
          />
          <DetailField
            label="Series"
            value={info.details.series}
            onsave={(series) => change({ series })}
            onwrite={(series) => keep({ series })}
          />
          <LanguageChoice value={info.details.language} ofBook={info.language} onchange={(language) => change({ language })} />
        </div>
      {/if}
      <CollectionChoice {book} look="buttons" />
      {#if info}
        <Rating value={info.details.rating} onchange={(rating) => change({ rating })} />
      {/if}
      {#if problem}
        <p class="problem" role="alert">{problem}</p>
      {/if}
      <div class="actions">
        <Button look="primary" onclick={() => onopen(id)}>{book.started ? "Continue reading" : "Start reading"}</Button>
        <Button look="danger-text" onclick={() => (removing = true)}>Remove from library</Button>
      </div>
    </div>
  </div>
  {#if removing}
    <RemoveBook {book} onclose={closeRemove} />
  {/if}
{/if}

<style>
  .back {
    margin-bottom: 20px;
  }

  .back :global(button) {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .columns {
    display: flex;
    align-items: flex-start;
    gap: 72px;
  }

  .cover {
    flex: none;
    width: 260px;
  }

  .cover-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 20px;
    margin-top: 20px;
  }

  .details {
    display: grid;
    flex: 1;
    gap: 28px;
    min-width: 0;
    max-width: 766px;
  }

  h1 {
    font: 400 32px/1.3 var(--book-font);
    overflow-wrap: anywhere;
  }

  .author {
    min-height: 20px;
    margin-top: -24px;
    color: var(--secondary-text);
  }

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

  .fields {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
  }

  .problem {
    color: var(--danger);
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px 20px;
  }

  @media (max-width: 900px) {
    .columns {
      gap: 32px;
    }

    .cover {
      width: 160px;
    }

    .fields {
      grid-template-columns: 1fr;
    }
  }
</style>
