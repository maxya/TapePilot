# 0002 · Job transitions and write authority

The scheduler and SQLite store share a single backend process. Each transition requires job-specific evidence. A read-only operation can finish from RUNNING. A managed write must enter VERIFYING after close and pass exact readback before the store publishes success. An uncertain write or close requires recovery.

```mermaid
stateDiagram-v2
  [*] --> QUEUED
  QUEUED --> PREFLIGHT
  QUEUED --> CANCELLED
  PREFLIGHT --> CANCELLED: no possible write
  PREFLIGHT --> WAITING_MEDIA
  WAITING_MEDIA --> PREFLIGHT: operator inserts / checks media
  PREFLIGHT --> RUNNING
  RUNNING --> VERIFYING: managed write / readback
  RUNNING --> SUCCEEDED: read-only or restore complete
  VERIFYING --> SUCCEEDED
  PREFLIGHT --> FAILED
  WAITING_MEDIA --> CANCELLED
  RUNNING --> FAILED: known no uncertain write
  VERIFYING --> RECOVERY_REQUIRED: write or integrity uncertain
  RUNNING --> RECOVERY_REQUIRED: uncertain write
  RUNNING --> CANCEL_REQUESTED
  VERIFYING --> CANCEL_REQUESTED
  CANCEL_REQUESTED --> CANCELLED: no uncertain effects
  CANCEL_REQUESTED --> RECOVERY_REQUIRED: possible write
```

The v1 media schemas describe record structure. Write authority also requires a single-use permit bound to the operation, durable intent, lease, drive, profile, fresh media identity, generation and position. Initialization requires separate local confirmation. Only the simulator issues write permits. [Checked streaming and managed media](0003-stream-and-media.md) · [Scheduler cancellation and media recheck](0004-scheduler-cancellation.md)
