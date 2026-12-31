<script lang="ts">
  import { chooseLanguage, getLanguageMenu, type LanguageMenu } from "../api/reader";
  import { notSaved } from "../ui/messages";
  import Popup from "../ui/Popup.svelte";
  import { stepFrom } from "./steps";

  interface Props {
    bookId: string;
    sectionId: string;
    /** The number of the listing in its section. */
    block: number;
    /** The label that opened the menu. */
    opener: HTMLElement;
    onchange: () => Promise<void>;
    onclose: () => void;
  }

  let { bookId, sectionId, block, opener, onchange, onclose }: Props = $props();

  let menu = $state.raw<LanguageMenu>();
  let forAll = $state(false);
  let failed = $state(false);
  let list = $state<HTMLElement>();

  const chosen = $derived(forAll ? menu?.all : menu?.own);
  const choices = $derived([
    { name: "Automatic", language: null },
    { name: "Plain text", language: "" },
    ...(menu?.languages ?? []).map((language) => ({ name: language, language })),
  ]);

  $effect(() => {
    getLanguageMenu(bookId, sectionId, block).then(
      (loaded) => (menu = loaded),
      (error) => {
        console.error("load language menu", error);
        onclose();
      },
    );
  });

  $effect(() => list?.querySelector<HTMLElement>("[aria-pressed='true']")?.focus());

  async function choose(language: string | null) {
    failed = false;
    try {
      await chooseLanguage(bookId, sectionId, block, forAll, language);
      await onchange();
      onclose();
    } catch (error) {
      console.error("choose language", error);
      failed = true;
    }
  }

  /** The arrow keys move in the menu. Without this, they turn the page. */
  function handleKey(event: KeyboardEvent) {
    if (!event.key.startsWith("Arrow")) {
      return;
    }
    event.stopPropagation();
    const buttons = [...list!.querySelectorAll("button")];
    const next = stepFrom(buttons.indexOf(event.target as HTMLButtonElement), event.key, buttons.length);
    if (next !== undefined) {
      event.preventDefault();
      buttons[next].focus();
    }
  }
</script>

{#if menu}
  <Popup label="Language of this listing" anchor={opener.getBoundingClientRect()} width={280}>
    <!-- The buttons and radio buttons inside have the focus. -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="menu" onkeydown={handleKey}>
      {#if menu.canChooseAll}
        <div class="scope" role="radiogroup" aria-label="What changes">
          <label>
            <input class="visually-hidden" type="radio" name="scope" value={false} bind:group={forAll} />
            This listing
          </label>
          <label>
            <input class="visually-hidden" type="radio" name="scope" value={true} bind:group={forAll} />
            All {menu.label || "plain"} listings
          </label>
        </div>
      {/if}
      <div class="languages" role="group" aria-label="Language" bind:this={list}>
        {#each choices as { name, language } (name)}
          <button type="button" aria-pressed={language === (chosen ?? null)} onclick={() => choose(language)}>{name}</button>
        {/each}
      </div>
      {#if failed}
        <p role="alert">{notSaved}</p>
      {/if}
    </div>
  </Popup>
{/if}

<style>
  .menu {
    padding: 8px;
    font-size: 13px;
  }

  .scope {
    display: flex;
    gap: 4px;
    margin-bottom: 8px;
    padding-bottom: 8px;
    border-bottom: 1px solid var(--line);
  }

  label {
    position: relative;
    flex: 1 1 auto;
    padding: 6px 8px;
    border-radius: 8px;
    color: var(--secondary-text);
    text-align: center;
    white-space: nowrap;
  }

  label:hover {
    color: var(--ink);
  }

  label:has(:checked) {
    background: var(--line);
    color: var(--ink);
  }

  label:has(:focus-visible) {
    outline: 2px solid var(--accent);
    outline-offset: 1px;
  }

  .languages {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 2px 4px;
    overflow: auto;
    max-height: min(400px, 60vh);
  }

  button {
    padding: 6px 10px;
    border-radius: 8px;
    outline-offset: -2px;
    text-align: left;
  }

  button:hover {
    background: var(--line);
  }

  button[aria-pressed="true"] {
    color: var(--accent);
    font-weight: 600;
  }

  p {
    padding: 8px 10px 4px;
    color: var(--danger);
  }
</style>
