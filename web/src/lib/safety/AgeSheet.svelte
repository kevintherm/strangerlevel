<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  let { onagree, onclose }: { onagree: () => void; onclose: () => void } = $props();

  const rules = ['ageRule1', 'ageRule2', 'ageRule3', 'ageRule4'] as const;
</script>

<Sheet id="age-title" title={i18n.t('ageTitle')} {onclose}>
  {#snippet text()}
    <ul>
      {#each rules as rule (rule)}
        <li><Icon name="check" />{i18n.t(rule)}</li>
      {/each}
    </ul>
  {/snippet}
  <button class="primary" type="button" onclick={onagree}>{i18n.t('ageAgree')}</button>
  <button class="plain" type="button" onclick={onclose}>{i18n.t('ageLater')}</button>
  <p class="once">{i18n.t('ageOnce')}</p>
</Sheet>

<style>
  ul {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    margin-top: var(--spacing-m);
    list-style: none;
  }

  li {
    display: flex;
    align-items: flex-start;
    gap: var(--spacing-s);
  }

  li :global(svg) {
    color: var(--color-accent-text);
  }

  .once {
    padding-bottom: var(--spacing-xs);
    text-align: center;
    color: var(--color-muted);
    font-size: var(--text-xs);
  }
</style>
