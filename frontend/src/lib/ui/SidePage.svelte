<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    title: string;
    /** The column on the left. It stays in place while the page scrolls. */
    side: Snippet;
    /** What is next to the title. */
    actions?: Snippet;
    children: Snippet;
  }

  let { title, side, actions, children }: Props = $props();
</script>

<main>
  <div class="top">
    <h1>{title}</h1>
    {@render actions?.()}
  </div>
  <div class="columns">
    <div class="side">{@render side()}</div>
    <div class="content">{@render children()}</div>
  </div>
</main>

<style>
  main {
    flex: 1;
    overflow-y: auto;
    padding: 28px 92px 64px;
    animation: fade-in var(--soft);
  }

  .top {
    display: flex;
    align-items: center;
    gap: 20px;
    margin-bottom: 20px;
  }

  h1 {
    margin-right: auto;
    font: 400 34px/1.3 var(--book-font);
  }

  .columns {
    display: flex;
    align-items: flex-start;
    gap: 72px;
  }

  .side {
    position: sticky;
    top: 0;
    flex: none;
    width: 220px;
  }

  .content {
    flex: 1;
    min-width: 0;
    max-width: 680px;
  }

  @media (max-width: 900px) {
    main {
      padding: 28px 32px 48px;
    }

    .columns {
      gap: 32px;
    }

    .side {
      width: 150px;
    }
  }
</style>
