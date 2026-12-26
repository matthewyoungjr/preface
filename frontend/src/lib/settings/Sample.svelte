<script lang="ts">
  import { settings } from "../ui/settings.svelte";
  import SampleCode from "./SampleCode.svelte";
  import "../reader/book-text.css";
</script>

<!-- It uses the styles of a real book, so it shows what the reader will show. -->
<section aria-label="Sample" class={{ two: settings.pages === 2 }}>
  <div class="book-text">
    <p>
      I went to the woods because I wished to live deliberately, to front only the essential facts of life, and see if I
      could not learn what it had to teach.
    </p>
  </div>
  <SampleCode />
</section>

<style>
  section {
    display: grid;
    gap: 20px;
    margin: 18px 0 8px;
    padding: 24px;
    border: 1px solid var(--line);
    border-radius: 12px;
    user-select: none;
    -webkit-user-select: none;
  }

  .two {
    grid-template-columns: 1fr 1fr;
    gap: 40px;
  }

  section > :global(*) {
    min-width: 0;
  }
</style>
