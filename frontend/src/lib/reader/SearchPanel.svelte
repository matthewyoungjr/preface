<script lang="ts">
  import type { Match, OpenedBook } from "../api/reader";
  import { chapterTitle } from "./chapters";
  import type { Search } from "./search.svelte";

  interface Props {
    book: OpenedBook;
    search: Search;
    ongo: (match: Match) => void;
  }

  let { book, search, ongo }: Props = $props();
  let field: HTMLInputElement;
  let timer: number | undefined;

  export function focus() {
    field.focus();
    field.select();
  }

  $effect(() => {
    field.focus();
    return () => clearTimeout(timer);
  });

  const summary = $derived.by(() => {
    const count = search.matches.length;
    switch (true) {
      case search.status === "failed":
        return "The search didn’t work. Try again.";
      case search.status === "idle":
        return "";
      case search.hasMore:
        return `First ${count} matches`;
      default:
        return count === 0 ? "No matches" : count === 1 ? "1 match" : `${count} matches`;
    }
  });

  function handleInput() {
    clearTimeout(timer);
    timer = setTimeout(() => void search.run(), 150);
  }

  function handleKey(event: KeyboardEvent) {
    const next = event.key === "Enter" && !event.isComposing && search.next();
    if (next) {
      ongo(next);
    }
  }

  function place(match: Match): string {
    const section = book.sections!.findIndex((section) => section.id === match.sectionId);
    const title = chapterTitle(book.contents ?? [], section, match.startBlock);
    return [title, match.inNote && "Footnote"].filter(Boolean).join(", ");
  }
</script>

<aside aria-label="Search">
  <input
    type="search"
    aria-label="Search in this book"
    placeholder="Search in this book"
    autocomplete="off"
    spellcheck="false"
    bind:value={search.query}
    bind:this={field}
    oninput={handleInput}
    onkeydown={handleKey}
  />
  <p aria-live="polite">{summary}</p>
  <ul>
    {#each search.matches as match (match)}
      <li>
        <button type="button" aria-current={match === search.current} onclick={() => ongo(match)}>
          {match.before}<b>{match.quote}</b>{match.after}
          <span>{place(match)}</span>
        </button>
      </li>
    {/each}
  </ul>
</aside>

<style>
  aside {
    display: flex;
    flex: none;
    flex-direction: column;
    width: 296px;
    box-sizing: border-box;
    padding: 4px 0 0;
    border-right: 1px solid var(--line);
  }

  input {
    flex: none;
    height: 40px;
    box-sizing: border-box;
    margin: 0 16px 0 28px;
    padding: 0 12px;
    border: 1px solid var(--line);
    border-radius: 9px;
    background: var(--panel);
    color: var(--ink);
    font: inherit;
    appearance: none;
  }

  input::placeholder {
    color: var(--secondary-text);
  }

  p {
    flex: none;
    min-height: 18px;
    padding: 12px 28px 6px;
    color: var(--secondary-text);
    font-size: 13px;
    line-height: 18px;
  }

  ul {
    flex: 1;
    overflow-y: auto;
    padding: 0 12px 24px 20px;
    list-style: none;
  }

  button {
    display: block;
    width: 100%;
    padding: 10px 8px;
    border: 0;
    border-radius: 7px;
    background: none;
    color: var(--ink);
    font: 14px/21px var(--book-font);
    text-align: left;
    overflow-wrap: anywhere;
    cursor: default;
  }

  button:hover {
    background: var(--panel);
  }

  button[aria-current="true"] {
    background: var(--line);
  }

  button[aria-current="true"] span {
    color: var(--ink);
  }

  button:focus-visible {
    outline-offset: -2px;
  }

  b {
    color: var(--accent);
    font-weight: 600;
  }

  span {
    display: block;
    margin-top: 2px;
    color: var(--secondary-text);
    font: 12px/16px -apple-system, system-ui, sans-serif;
  }
</style>
