# Direct LAN administration

The drive host owns SQLite and runs the single scheduler. A second machine can administer this process through an opt-in HTTPS listener bound to a selected host address. Both the configured direct client IP and a high-entropy bearer secret authorize each request. A server-side digest permits credential checks without retaining the usable key. Certificate trust is provisioned out of band.

The two listeners share operational handlers and resource limits. The LAN client polls job events. Browser session management and CSRF remain on the existing console. The single machine credential grants full operational administration. Its source address requires a direct, source-preserving network path.

Physical discovery requires a supervised local command. A successful diagnostic can be deliberately published into private backend state for remote inspection. Its timestamp and origin describe a historical observation. Polling this endpoint cannot cause device access. Simulator results and published observations do not qualify a physical drive or authorize writes.
