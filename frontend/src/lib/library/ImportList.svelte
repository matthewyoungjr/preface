<script lang="ts">
  import Button from "../ui/Button.svelte";
  import { imports, type ImportRow } from "./imports.svelte";

  let { rows, onopen }: { rows: ImportRow[]; onopen: (id: string) => void } = $props();

  function fileName(path: string): string {
    return path.slice(path.lastIndexOf("/") + 1);
  }
</script>

<section>
  <h2>Just added</h2>
  <ul>
    {#each rows as row (row.id)}
      <li>
        <div class="file">
          <p class="name">{fileName(row.path)}</p>
          <p class={["message", { failed: row.state === "failed" }]} role="status">{row.message}</p>
        </div>
        {#if row.state === "failed"}
          <Button aria-label="Remove {fileName(row.path)} from this list" onclick={() => imports.dismiss(row)}>Remove</Button>
        {:else if row.state === "added"}
          <Button aria-label="Open {fileName(row.path)}" onclick={() => onopen(row.bookId)}>Open</Button>
        {:else}
          <Button aria-label="Stop {fileName(row.path)}" onclick={() => imports.stop(row)}>Stop</Button>
        {/if}
      </li>
    {/each}
  </ul>
</section>

<style>
  section {
    max-width: 744px;
    margin-top: 40px;
  }

  h2 {
    margin-bottom: 8px;
    font-size: 14px;
    font-weight: 600;
  }

  ul {
    list-style: none;
  }

  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
    padding: 12px 0;
    border-bottom: 1px solid var(--line);
  }

  .file {
    min-width: 0;
  }

  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .message {
    color: var(--secondary-text);
    font-variant-numeric: tabular-nums;
  }

  .failed {
    color: var(--danger);
  }
</style>
