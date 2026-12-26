<script lang="ts">
  import Button from "../ui/Button.svelte";
  import TopBar from "../ui/TopBar.svelte";
  import Appearance from "./Appearance.svelte";
  import Code from "./Code.svelte";
  import Reading from "./Reading.svelte";
  import ResetSettings from "./ResetSettings.svelte";
  import Shortcuts from "./Shortcuts.svelte";
  import Storage from "./Storage.svelte";

  let { onclose, onlibrary }: { onclose: () => void; onlibrary: () => void } = $props();

  const topics = { Appearance, Reading, Code, Library: Storage, Shortcuts };
  let topic = $state<keyof typeof topics>("Appearance");
  let resetting = $state(false);
  let nav: HTMLElement;

  const Topic = $derived(topics[topic]);

  $effect(() => nav.querySelector("button")?.focus());

  /** Escape closes the dialog first. */
  function handleKey(event: KeyboardEvent) {
    if (event.key === "Escape" && !resetting) {
      event.preventDefault();
      onclose();
    }
  }
</script>

<svelte:window onkeydown={handleKey} />

<div class="settings">
  <TopBar current="settings" {onlibrary} onsettings={() => {}}>
    <Button onclick={onclose}>Done</Button>
  </TopBar>
  <main>
    <h1>Settings</h1>
    <div class="columns">
      <nav aria-label="Topics" bind:this={nav}>
        {#each Object.keys(topics) as name (name)}
          <button
            type="button"
            aria-current={name === topic ? "true" : undefined}
            onclick={() => (topic = name as keyof typeof topics)}
          >
            {name}
          </button>
        {/each}
        <div class="reset"><Button look="danger-text" onclick={() => (resetting = true)}>Reset to defaults</Button></div>
      </nav>
      <section aria-label={topic}><Topic /></section>
    </div>
  </main>
</div>
{#if resetting}
  <ResetSettings onclose={() => (resetting = false)} />
{/if}

<style>
  .settings {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
  }

  main {
    flex: 1;
    overflow-y: auto;
    padding: 28px 92px 64px;
  }

  h1 {
    margin-bottom: 20px;
    font: 400 34px/1.3 var(--book-font);
  }

  .columns {
    display: flex;
    align-items: flex-start;
    gap: 72px;
  }

  nav {
    position: sticky;
    top: 0;
    flex: none;
    width: 220px;
  }

  nav > button {
    display: block;
    width: 100%;
    margin-bottom: 2px;
    padding: 12px;
    border: 0;
    border-radius: 8px;
    background: none;
    color: var(--ink);
    font: inherit;
    text-align: left;
    cursor: default;
  }

  nav > button[aria-current] {
    background: var(--line);
  }

  .reset {
    margin-top: 20px;
    padding: 0 12px;
  }

  section {
    flex: 1;
    min-width: 0;
    max-width: 680px;
  }

  section :global(.row) {
    border-bottom: 1px solid var(--line);
  }

  @media (max-width: 900px) {
    main {
      padding: 28px 32px 48px;
    }

    .columns {
      gap: 32px;
    }

    nav {
      width: 150px;
    }
  }
</style>
