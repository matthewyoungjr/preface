<script lang="ts">
  import { getSpaceUsed, showLibraryFolder } from "../api/library";
  import { library } from "../library/library.svelte";
  import Button from "../ui/Button.svelte";
  import { showFolderLabel } from "../ui/macos";
  import { formatBytes } from "./bytes";

  let failed = $state(false);

  async function showFolder() {
    try {
      await showLibraryFolder();
      failed = false;
    } catch (error) {
      console.error("show library folder", error);
      failed = true;
    }
  }
</script>

<div class="row">
  <span>Books</span>
  <span class="value">{library.books.length}</span>
</div>
<div class="row">
  <span>Space used</span>
  <span class="value">
    {#await getSpaceUsed() then bytes}{formatBytes(bytes)}{:catch}Unknown{/await}
  </span>
</div>
<div class="row">
  <span>Library folder</span>
  <Button onclick={showFolder}>{showFolderLabel}</Button>
</div>
{#if failed}
  <p role="alert">The folder couldn't be opened.</p>
{/if}

<style>
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 50px;
  }

  .value {
    color: var(--secondary-text);
    font-variant-numeric: tabular-nums;
  }

  p {
    padding: 12px 0;
    color: var(--danger);
  }
</style>
