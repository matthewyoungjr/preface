<script lang="ts">
  import Button from "../ui/Button.svelte";
  import SideList from "../ui/SideList.svelte";
  import SidePage from "../ui/SidePage.svelte";
  import TopBar from "../ui/TopBar.svelte";
  import Appearance from "./Appearance.svelte";
  import Code from "./Code.svelte";
  import Reading from "./Reading.svelte";
  import ResetSettings from "./ResetSettings.svelte";
  import Shortcuts from "./Shortcuts.svelte";
  import Storage from "./Storage.svelte";

  interface Props {
    onclose: () => void;
    onlibrary: () => void;
    onnotebook: () => void;
  }

  let { onclose, onlibrary, onnotebook }: Props = $props();

  const topics = { Appearance, Reading, Code, Library: Storage, Shortcuts };
  let topic = $state<keyof typeof topics>("Appearance");
  let resetting = $state(false);
  let list: SideList;

  const Topic = $derived(topics[topic]);

  $effect(() => list.focus());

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
  <TopBar current="settings" {onlibrary} {onnotebook} onsettings={() => {}}>
    <Button onclick={onclose}>Done</Button>
  </TopBar>
  <SidePage title="Settings">
    {#snippet side()}
      <SideList
        bind:this={list}
        label="Topics"
        items={Object.keys(topics).map((name) => ({ id: name, name }))}
        current={topic}
        onselect={(name) => (topic = name as keyof typeof topics)}
      />
      <div class="reset"><Button look="danger-text" onclick={() => (resetting = true)}>Reset to defaults</Button></div>
    {/snippet}
    <section aria-label={topic}><Topic /></section>
  </SidePage>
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

  .reset {
    margin-top: 20px;
    padding: 0 12px;
  }

  section :global(.row) {
    border-bottom: 1px solid var(--line);
  }
</style>
