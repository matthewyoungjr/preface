<script lang="ts">
  import type { BookSummary } from "../api/library";
  import { changeSettings, settings } from "../ui/settings.svelte";
  import CoversView from "./CoversView.svelte";
  import { library } from "./library.svelte";
  import ListView from "./ListView.svelte";
  import RemoveBook from "./RemoveBook.svelte";
  import { groups } from "./shelf";

  let { onopen, ondetails }: { onopen: (id: string) => void; ondetails: (id: string) => void } = $props();
  let removing = $state.raw<BookSummary>();

  const remove = (book: BookSummary) => (removing = book);

  /** The covers have no collections to choose from. */
  function showCovers() {
    if (!groups.some(({ id }) => id === library.group)) {
      library.group = "all";
    }
    changeSettings({ libraryView: "covers" });
  }
</script>

{#if settings.libraryView === "list"}
  <ListView {onopen} {ondetails} onremove={remove} oncovers={showCovers} />
{:else}
  <CoversView {onopen} {ondetails} onlist={() => changeSettings({ libraryView: "list" })} />
{/if}
{#if removing}
  <RemoveBook book={removing} onclose={() => (removing = undefined)} />
{/if}
