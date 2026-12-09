# 0009 · Keep current integrity separate from historical readback

An archive's expected raw data digest, byte count, commit digest and verification provenance describe the baseline used for future comparisons. A previously successful read also has a historical timestamp. None of those facts establishes that a later read succeeded.

Standalone verification binds a read-only attempt to the fresh managed volume header. A damaged pair loses its current verified state. A later pair that could not be checked remains uncertain. The catalog can still describe and recover a verified prefix. A checkpoint for matching bytes supplies no tape write authority. The job terminal transition and its assessment must agree before an operator sees a final result. Wrong media before identity binding cannot disprove anything about the requested cartridge.

Restore compares actual bytes read from the matched managed source before extracting from its private spool. A source digest or byte-count mismatch invalidates that archive. A local scratch-space, extraction or destination error does not invalidate the cartridge's historical evidence. Re-import compares the fresh managed header and contiguous pairs with the catalog. A corrupt previously cataloged pair or a clean EOD that arrives too early is a mismatch. The operator can inspect original expected hashes even when restore planning is refused.

A new successful read-only verification can establish current integrity. Releasing quarantine, changing a seal and enabling write enrollment require separate operator policy. Restoring requires its own complete spool and safe extraction graph checks.

Migration 014 also withdraws stale green assessments on upgrade from catalogs that recorded failed readback before this decision. It preserves explicitly checked prefixes and later independent evidence. After an interrupted process, staged observations from an unclosed reader cannot become successful verification records. Existing confirmed failures and prior successful timestamps remain available.
