<script lang="ts">
  import { untrack } from "svelte";
  import { forgetLost, getLostHighlights, getRepair, onRepairProgress, type LostHighlight, type Repair } from "../api/library";
  import { library } from "./library.svelte";
  import LostHighlights from "./LostHighlights.svelte";

  /** Settings hides this line, and a dialog would lie on top of Settings. */
  let { active }: { active: boolean } = $props();
  let repair = $state.raw<Repair>();
  let lost = $state.raw<LostHighlight[]>([]);

  const text = $derived(repair?.total ? `Improving your PDFs, ${repair.current} of ${repair.total}` : repair?.problem);

  async function show(now: Repair) {
    repair = now;
    if (now.total === 0) {
      lost = await getLostHighlights();
    }
  }

  async function start() {
    const now = await getRepair();
    // An event that came first is newer.
    if (!repair) {
      await show(now);
    }
  }

  async function update(now: Repair) {
    await Promise.all([show(now), now.total === 0 && library.load()]);
  }

  async function forget() {
    lost = [];
    await forgetLost();
  }

  const logged = (action: Promise<void>) => void action.catch((error) => console.error("show repair", error));

  $effect(() => {
    const stop = onRepairProgress((now) => logged(update(now)));
    untrack(() => logged(start()));
    return stop;
  });
</script>

{#if text}
  <p role="status">{text}</p>
{/if}
{#if active && lost.length > 0}
  <LostHighlights {lost} onclose={() => logged(forget())} />
{/if}

<style>
  p {
    padding: 10px 24px;
    color: var(--secondary-text);
    font-size: 12px;
    text-align: center;
    animation: fade-in var(--soft);
  }
</style>
