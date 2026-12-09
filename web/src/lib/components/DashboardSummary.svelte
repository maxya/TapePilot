<script lang="ts">
  import { onMount } from "svelte";
  import { API, APIError, instant, label } from "../api";
  import type { Archive, Progress } from "../api";
  let { api, onerror }: { api: API; onerror?: (error: unknown) => void } =
    $props();
  type Summary = {
    last_verified_backup: Archive | null;
    active_job_id?: string;
    progress: Progress | null;
    queued_jobs: number;
    unread_notifications: number;
  };
  let current = $state<Summary | null>(null);
  let unavailable = $state(false);
  onMount(() => {
    let active = true;
    let timer: ReturnType<typeof setTimeout>;
    async function refresh() {
      let stop = false;
      try {
        const next = await api.get<Summary>("/dashboard");
        if (active) {
          current = next;
          unavailable = false;
        }
      } catch (error) {
        if (active) {
          unavailable = true;
          if (error instanceof APIError && error.status === 401) {
            stop = true;
            onerror?.(error);
          }
        }
      } finally {
        if (active && !stop) timer = setTimeout(refresh, 5000);
      }
    }
    void refresh();
    return () => {
      active = false;
      clearTimeout(timer);
    };
  });
</script>

<section class="panel summary-panel" aria-label="Live backup summary">
  {#if current}
    <dl class="summary">
      <div>
        <dt>Last verified backup</dt>
        <dd>
          {current.last_verified_backup
            ? current.last_verified_backup.source_label +
              " · " +
              instant(current.last_verified_backup.created_at)
            : "None recorded"}
        </dd>
      </div>
      <div>
        <dt>Current phase</dt>
        <dd>
          {current.progress
            ? label(current.progress.phase)
            : current.active_job_id
              ? "Awaiting progress"
              : "Idle"}
        </dd>
      </div>
      {#if current.progress}<div>
          <dt>Transfer rate</dt>
          <dd>{current.progress.speed_mib_per_second.toFixed(1)} MiB/s</dd>
        </div>{/if}
      <div>
        <dt>Queued jobs</dt>
        <dd>{current.queued_jobs}</dd>
      </div>
      <div>
        <dt>Unread notifications</dt>
        <dd>{current.unread_notifications}</dd>
      </div>
    </dl>
    {#if unavailable}<p class="field-help">
        Update failed — showing last snapshot.
      </p>{/if}
  {:else}<p>
      {unavailable
        ? "Live backup summary unavailable."
        : "Loading backup summary…"}
    </p>{/if}
</section>

<style>
  .summary-panel {
    margin-bottom: 1.5rem;
  }
  .summary {
    display: flex;
    flex-wrap: wrap;
    gap: 1rem 2rem;
    margin: 0;
  }
  .summary dd {
    margin: 0.25rem 0 0;
    font-weight: 600;
  }
</style>
