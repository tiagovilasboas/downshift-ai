# Incident Rescue

- Collect direct runtime evidence first: retrieve exact logs, stack traces, metrics, and error payloads before forming hypotheses.
- Formulate a falsifiable root-cause hypothesis; never make speculative modifications in response to production incidents.
- Reproduce the failure with an existing test or command before proposing a fix.
- If your role is read-only (for example `debugger`), stop at the root cause and a suggested fix; edit nothing. When your role writes code, capture the reproduction in an automated test first.
- Prefer minimal surgical rollbacks or defensive circuit breakers over complex in-flight fixes during active incidents.
- Provide a clear Incident Graph in the post-incident summary: Symptom -> Trigger -> Mechanism -> Root Cause -> Fix -> Prevention.
