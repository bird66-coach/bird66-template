<script lang="ts">
  import { icons, type IconName } from './icons';

  let { name }: { name: IconName } = $props();
</script>

<!-- The markup is one of the closed map's files from the pinned package, never anything else. -->
<span class="icon" aria-hidden="true">{@html icons[name]}</span>

<style>
  .icon :global(svg) {
    width: 1em;
    height: 1em;
  }
</style>
