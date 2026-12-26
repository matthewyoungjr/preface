<script lang="ts">
  // Each part has the class that Go gives to its kind of code.
  const lines = [
    [["c", "// Count the words in a text."]],
    [["k", "func"], ["", " "], ["f", "count"], ["", "(text "], ["k", "string"], ["", ") "], ["k", "map"], ["", "["], ["k", "string"], ["", "]"], ["k", "int"], ["", " {"]],
    [["", "\tseen := "], ["f", "make"], ["", "("], ["k", "map"], ["", "["], ["k", "string"], ["", "]"], ["k", "int"], ["", ", "], ["n", "64"], ["", ")"]],
    [["", "\t"], ["k", "for"], ["", " _, word := "], ["k", "range"], ["", " strings."], ["f", "Fields"], ["", "(strings."], ["f", "ToLower"], ["", "(strings."], ["f", "ReplaceAll"], ["", "(text, "], ["s", '"-"'], ["", ", "], ["s", '" "'], ["", "))) {"]],
    [["", "\t\tseen[word]++"]],
    [["", "\t}"]],
    [["", "\t"], ["k", "return"], ["", " seen"]],
    [["", "}"]],
  ];
</script>

<div class="book-text">
  <div class="listing">
    <div data-kind="code">
      <pre><code>{#each lines as line}<span class="line">{#each line as [kind, text]}<span class={kind}>{text}</span>{/each}</span>{/each}</code></pre>
    </div>
  </div>
</div>

<style>
  .listing {
    margin: 0;
  }
</style>
