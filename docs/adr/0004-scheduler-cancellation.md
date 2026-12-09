# 0004 · Durable scheduler cancellation and media recheck

Allow PREFLIGHT → CANCELLED only when no durable write-open possibility exists and the executor has returned after closing its resources. A failed or canceled write-open possibility always requires recovery and quarantines media. An operator request is persisted before signaling the active execution context. Cancellation during blocked I/O stays pending until the executor returns, preserving the single active slot.

A waiting job releases the active slot. The operator recheck records a durable eligibility flag. The normal transactional claim consumes that flag and moves WAITING_MEDIA → PREFLIGHT. Idle scheduler ticks only consider ready jobs and do not probe devices or repeatedly execute waiting jobs. Queued and waiting jobs survive restart. Active jobs use conservative startup reconciliation. Executor success is persisted by the engine's atomic publication methods. A nil executor return without completion evidence becomes a failure.

Local CLI enrollment binds a managed volume to a drive and profile, with an operator reference and audit history. Imported media starts unarmed. Revocation is durable and checked at each new write boundary. Initialization continues to require a separate per-job local confirmation and fresh blank observation, and does not enroll the resulting volume automatically.
