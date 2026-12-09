# Architecture

The analytics module is a pure Go aggregation core plus a standard-library HTTP adapter. `Analyze` validates all supplied matter records, rejects duplicate IDs and invalid state transitions, and deterministically computes counts, open deadlines, a sorted assignee workload, average cycle time across completed matters, and completed-matter SLA performance. An optional `as_of` timestamp makes deadline metrics reproducible; if omitted, UTC current time is used.

Cycle time is the mean duration from opening to closing. SLA attainment compares each completed matter's close time to its due time; the denominator is completed matters only. Open matters contribute to overdue/due-soon and active workload measures. High-risk count uses deadline proximity and maximum complexity (5) as transparent workflow flags, not as legal conclusions.

`Handler()` exposes health, illustrative sample metrics, and POST-based analysis of caller-supplied JSON. The HTTP service is stateless and has no external dependencies; upstream systems are responsible for authorization, durable storage, and protecting client-identifying information.
