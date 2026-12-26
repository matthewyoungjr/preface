<script lang="ts">
  import { shortcuts } from "../ui/macos";
</script>

<dl>
  {#each Object.entries(shortcuts) as [action, keys] (action)}
    <div class="row">
      <dt>{action}</dt>
      <dd>{keys}</dd>
    </div>
  {/each}
</dl>

<style>
  dl,
  dd {
    margin: 0;
  }

  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 48px;
  }

  dd {
    color: var(--secondary-text);
  }
</style>
