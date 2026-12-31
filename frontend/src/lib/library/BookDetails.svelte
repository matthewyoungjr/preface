<script lang="ts">
  import { untrack } from "svelte";
  import { chooseImage, type BookSummary } from "../api/library";
  import Button from "../ui/Button.svelte";
  import Icon from "../ui/Icon.svelte";
  import BookProgress from "./BookProgress.svelte";
  import CollectionChoice from "./CollectionChoice.svelte";
  import CoverChoice from "./CoverChoice.svelte";
  import DetailField from "./DetailField.svelte";
  import { EditedDetails } from "./edited-details.svelte";
  import LanguageChoice from "./LanguageChoice.svelte";
  import { library } from "./library.svelte";
  import LineField from "./LineField.svelte";
  import Rating from "./Rating.svelte";
  import RemoveBook from "./RemoveBook.svelte";

  interface Props {
    id: string;
    /** False when Settings covers the screen. */
    active: boolean;
    onopen: (id: string) => void;
    onclose: () => void;
  }

  let { id, active, onopen, onclose }: Props = $props();

  // A removed book stays on screen until the dialog has closed.
  let book = $state.raw<BookSummary>();
  let removing = $state(false);

  const edited = new EditedDetails(untrack(() => id));
  const info = $derived(edited.info);

  $effect.pre(() => {
    book = library.books.find((b) => b.id === id) ?? untrack(() => book);
  });
  $effect(() => void edited.load());

  async function changeCover() {
    const path = await chooseImage();
    if (path) {
      await edited.tryTo(library.setCover(id, path), "This image can’t be a cover. Choose a PNG or JPEG file of up to 20 MB.");
      await edited.load();
    }
  }

  async function useOriginalCover() {
    await edited.tryTo(library.setCover(id));
    await edited.load();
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
    <CoverChoice {book} isOwn={info?.hasOwnCover ?? false} onchoose={changeCover} onreset={useOriginalCover} />
    <div class="details">
      <h1>{book.title}</h1>
      <p class="author">{book.author}</p>
      <BookProgress {book} charCount={info?.charCount ?? 0} onmark={(status) => edited.tryTo(library.setStatus(id, status))} />
      {#if info}
        <div class="fields">
          <DetailField
            label="Title"
            value={info.details.title}
            required
            onsave={(title) => edited.change({ title })}
            onwrite={(title) => edited.keep({ title })}
          />
          <DetailField
            label="Author"
            value={info.details.author}
            onsave={(author) => edited.change({ author })}
            onwrite={(author) => edited.keep({ author })}
          />
          <DetailField
            label="Series"
            value={info.details.series}
            onsave={(series) => edited.change({ series })}
            onwrite={(series) => edited.keep({ series })}
          />
          <LanguageChoice value={info.details.language} ofBook={info.language} onchange={(language) => edited.change({ language })} />
        </div>
      {/if}
      <CollectionChoice {book} look="buttons" />
      {#if info}
        <Rating value={info.details.rating} onchange={(rating) => edited.change({ rating })} />
        <LineField {edited} />
      {/if}
      {#if edited.problem}
        <p class="problem" role="alert">{edited.problem}</p>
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

    .fields {
      grid-template-columns: 1fr;
    }
  }
</style>
