<script lang="ts">
  import type { Finding } from './api';
  import { placed } from './places';
  import copy from './copy.json';

  // The refusal block: for each passage the checks refused, the passage as it was written,
  // the rule's identifier, and the rule stated. A passage shaped like a key is not repeated.
  // A passage that stands in another field than the one saved is shown under that field's
  // label, and one in a document with the document's name too. One that stands in a row of a
  // list is shown under the row's. opening is a line said before the first.
  let {
    findings,
    more,
    field,
    labels,
    opening = '',
  }: {
    findings: Finding[];
    more: number;
    field: string;
    labels: Record<string, string>;
    opening?: string;
  } = $props();

  // A document's label is the name its operator gave it, which can read as a country's code.
  const inDocument = (finding: Finding) => finding.field === 'document';

  const t = {
    withheld: copy['console.business.refusal.withheld'],
    more: copy['console.business.refusal.more'],
  };
</script>

<div class="refusal">
  {#if opening}
    <p>{opening}</p>
  {/if}
  {#each findings as finding}
    <div class="finding">
      {#if finding.field !== field}
        <p class="field">{labels[finding.field] ?? finding.field}{inDocument(finding) ? ': ' + finding.label : ''}</p>
      {/if}
      {#if finding.label && !inDocument(finding)}
        <p class="field">{placed(finding.label)}</p>
      {/if}
      {#if finding.withheld}
        <p>{t.withheld}</p>
      {:else}
        <blockquote>{finding.passage}</blockquote>
      {/if}
      <p class="rule">{finding.rule}</p>
      <p>{finding.statement}</p>
    </div>
  {/each}
  {#if more > 0}
    <p>{t.more}{more}</p>
  {/if}
</div>

<style>
  .refusal {
    display: grid;
    gap: var(--space-4);
    padding: var(--space-4) var(--space-5);
    border: 1px solid var(--border);
    border-left: 2px solid var(--accent-500);
    border-radius: var(--radius-sm);
    background: var(--bg-card);
    font-family: var(--type-ui-font-family);
    font-size: var(--type-ui-font-size);
    line-height: var(--type-ui-line-height);
    color: var(--fg-2);
  }
  .finding {
    display: grid;
    gap: var(--space-1);
  }
  blockquote,
  p {
    margin: 0;
    overflow-wrap: anywhere;
  }
  blockquote {
    font-family: var(--type-body-font-family);
    font-size: var(--type-body-font-size);
    line-height: var(--type-body-line-height);
    white-space: pre-wrap;
    color: var(--fg-1);
  }
  .field {
    color: var(--fg-3);
  }
  .rule {
    font-weight: 500;
    color: var(--fg-1);
  }
</style>
