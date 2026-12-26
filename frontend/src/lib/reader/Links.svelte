<script lang="ts">
  import type { Snippet } from "svelte";
  import LinkAddress from "./LinkAddress.svelte";

  interface Props {
    onlink: (href: string) => void;
    /** The mark is the link to the footnote with this key. */
    onnote?: (key: string, mark: HTMLElement) => void;
    children: Snippet;
  }

  let { onlink, onnote, children }: Props = $props();
  let address = $state("");

  function linkAt(event: Event): HTMLAnchorElement | null {
    return event.target instanceof Element ? event.target.closest<HTMLAnchorElement>("a[href]") : null;
  }

  function follow(event: MouseEvent) {
    const link = linkAt(event);
    if (!link) {
      return;
    }
    event.preventDefault();
    if (link.dataset.note) {
      onnote?.(link.dataset.note, link);
    } else {
      onlink(link.getAttribute("href")!);
    }
  }

  function showAddress(event: Event) {
    const href = linkAt(event)?.getAttribute("href") ?? "";
    address = href.startsWith("#") ? "" : href;
  }

  const hideAddress = () => (address = "");
</script>

<!-- The handlers catch events from the links inside, which the keyboard can reach. -->
<!-- svelte-ignore a11y_no_static_element_interactions, a11y_click_events_have_key_events -->
<div
  onclick={follow}
  onauxclick={follow}
  onpointerover={showAddress}
  onpointerout={hideAddress}
  onfocusin={showAddress}
  onfocusout={hideAddress}
>
  {@render children()}
</div>
{#if address}
  <LinkAddress {address} />
{/if}

<style>
  div {
    display: contents;
  }
</style>
