<script lang="ts">
  // A text as the instance sent it: paragraphs parted at its empty lines, always as text and
  // never as markup.
  let { text }: { text: string } = $props();
  const paragraphs = $derived(text.split(/\n[^\S\n]*\n\s*/));
</script>

{#each paragraphs as paragraph, i (i)}
  <p>{paragraph}</p>
{/each}

<style>
  p {
    margin: 0;
    white-space: pre-line;
    overflow-wrap: anywhere;
  }
</style>
