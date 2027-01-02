# Non-goals

This page lists what apptest leaves out on purpose and why, for a developer deciding whether it fits or planning a change. These are design decisions, so open an issue to argue for one before sending a pull request.

| Left out | Reason |
| --- | --- |
| Evaluating alert rules in process | `promtool test rules` runs PromQL cases in CI. A LogQL evaluator would have to match Loki's, so `Tenant.Query` asks a real Loki |
| Starting Loki, or modelling the ruler | The test or its CI starts Loki and passes its URL. `Query` is one evaluation; a rule's `for` and labels stay with the caller |
| A LogQL parser beyond the subset the rule files use | Loki's parser comes only with the whole Loki module. An expression outside the subset fails the check, so nothing passes unread |
| A binary runner that starts the app | apptest checks rule files from the app's own tests; starting the built binary belongs to an outside-in test harness |
