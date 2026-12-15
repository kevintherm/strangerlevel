<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { api, type Report } from './api';
  import { reasonName, when } from './format';

  // One report: the reported device, how often it's been reported, and the
  // chat's first messages (the ones sent before encryption). Ban or ignore.
  let { report, banAfter, acted }: { report: Report; banAfter: number; acted: () => void } = $props();

  let busy = $state(false);
  let failed = $state(false);

  async function act(what: 'ban' | 'ignore') {
    busy = true;
    failed = false;
    try {
      await (what === 'ban' ? api.ban(report.id) : api.ignore(report.id));
      acted();
    } catch {
      failed = true;
    } finally {
      busy = false;
    }
  }
</script>

<section class="card side" aria-label={i18n.t('adminReportPicked')} aria-busy={busy}>
  <div>
    <p class="sub">{when(report.at)}</p>
    <h2 class="title">{reasonName(report.reason)}</h2>
  </div>

  <dl>
    <dt>{i18n.t('adminReported')}</dt>
    <dd><code>#{report.device}</code></dd>
    <dt>{i18n.t('adminReporters')}</dt>
    <dd>{i18n.t('adminOf', { n: report.reporters, of: banAfter })}</dd>
    <dt>{i18n.t('adminEarlier')}</dt>
    <dd>{report.earlier}</dd>
  </dl>

  <div>
    <h3>{i18n.t('adminFirst', { n: report.messages.length })}</h3>
    {#if report.messages.length === 0}
      <p class="note">{i18n.t('adminNoMessages')}</p>
    {:else}
      <div class="messages">
        {#each report.messages as m, i (i)}
          <div class="message" class:mine={m.from === 'reporter'}>
            <span class="who">{i18n.t(m.from === 'reporter' ? 'adminReporter' : 'adminReported')}</span>
            <p class="bubble">{m.text}</p>
          </div>
        {/each}
      </div>
      <p class="note">{i18n.t('adminEncrypted')}</p>
    {/if}
  </div>

  {#if report.status === ''}
    <div class="actions">
      <button type="button" class="ban" disabled={busy} onclick={() => act('ban')}>{i18n.t('adminBan')}</button>
      <button type="button" class="ignore" disabled={busy} onclick={() => act('ignore')}>{i18n.t('adminIgnore')}</button>
    </div>
    {#if failed}<p class="note" role="alert">{i18n.t('adminError')}</p>{/if}
    <p class="note">{i18n.t('adminFindsOut')}</p>
  {/if}
</section>

<style>
  .title {
    margin-top: var(--spacing-2xs);
    font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display);
  }

  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--spacing-xs) var(--spacing-m);
    font-size: var(--text-s);
  }

  dt {
    color: var(--color-muted);
  }

  dd {
    margin: 0;
    font-weight: var(--weight-bold);
  }

  h3 {
    font-size: var(--text-m);
  }

  .messages {
    margin: var(--spacing-s) 0;
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .message {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--spacing-2xs);
  }

  .message.mine {
    align-items: flex-end;
  }

  .who {
    font-size: var(--text-xs);
    color: var(--color-muted);
  }

  .bubble {
    max-width: 85%;
    padding: var(--spacing-xs) var(--spacing-s);
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-bubble) var(--radius-xs);
    background: var(--color-surface2);
    overflow-wrap: anywhere;
  }

  .mine .bubble {
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-xs) var(--radius-bubble);
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .actions {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--spacing-xs);
  }

  .actions button {
    min-height: var(--size-button-m);
    border-radius: var(--radius-pill);
    font-weight: var(--weight-bold);
  }

  .ban {
    background: var(--color-danger);
    color: var(--color-on-danger);
  }

  .ignore {
    background: var(--color-fill);
  }

  button:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
