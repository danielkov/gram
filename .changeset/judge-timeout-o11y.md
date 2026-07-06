---
"server": minor
---

Add timeout observability for the prompt-injection and LLM-as-a-judge judges. Judge timeouts now surface under a dedicated `outcome:timeout` metric tag (distinct from other `failure`s), the duration histograms drop useless sub-0.5s buckets in favour of finer resolution near the 10s call timeout, and fail-open logs carry the outcome. See `docs/runbooks/judge-timeout-monitors.md` for the accompanying Datadog monitor definitions.
