# Overlap guard and run coalescing

This page covers how scheduler stops two runs of one job from overlapping when they start from different processes, such as the daemon's timer and a `docker exec` trigger. It is for developers whose job can start from more than one entry point.

## The overlap guard

`TryLock(root, name)` takes a non-blocking `flock(2)` lock on one file of a directory, and `Unlock` releases it. `Lock` says which runs it serializes, and `TryLock` what it returns and what it records in the file.

With `TryLock` alone, a trigger that arrives mid-run is refused. With `Exclusive`, it can be recorded as a request, as `OutcomeQueued` says.

## The directory of the files

Every call on a file takes the directory as an `*os.Root` that your app has open, and the file as one name in it. `filesafe.OpenRootNoFollow` opens the directory and refuses a link in its place. Open it once at start, keep it open while you use the calls, and close it afterwards. scheduler never closes it.

- **No link is followed.** A link at the name, a FIFO, a socket or a directory is refused at once and stays as it is. The error matches `filesafe.ErrSymlinkTarget` or `filesafe.ErrNotRegular`, and a call that only reads answers that it knows nothing. An `Exclusive` whose counter file alone is refused still runs its job, as [after any other failure of that file](#counter-file-failures-and-panics).
- **The directory stays the one you opened,** also when somebody renames it and puts another one in its place.
- **New files are made with mode 0600,** for the app's user alone.

Choose a directory that only the app's user and root can change, such as one of the container's own, below parents that nobody else can rename. Who can replace the lock file there can let two runs start at once. A hard link counts as the file itself, so it can have another file written over.

## Run coalescing across processes

`Exclusive` runs at most one job at a time among the calls that share its directory. Open the same directory for `NewExclusive` at every entry point of the job, such as the daemon's tick and a subcommand that an operator or an external scheduler runs with `docker exec`. `Outcome` says what a call records when the job is busy, and `WithQueueCapacity` sets how many requests the queue holds.

After the job returns, with or without an error, the holder checks the counter file `cycle.queued`. It takes one request before each rerun, until a deferral rule or a counter file failure below stops it. The counter file schedules no work on its own. When a later call clears a positive count as it starts and then calls the job, that run covers the requests it cleared.

```go
root, err := filesafe.OpenRootNoFollow("/config")
if err != nil {
	return err
}
defer root.Close()
ex := scheduler.NewExclusive(root, scheduler.WithLogger(logger))

// Daemon ticks use skip mode.
scheduler.RunLoop(ctx, func(ctx context.Context) {
	_, err := ex.RunOrSkip(func() error { return runCycle(ctx) })
	if err != nil {
		logger.Error("timer run failed", "err", err)
	}
}, scheduler.LoopOptions{Cadence: scheduler.Scheduled(sched.Interval)})

// Poll subcommand, run by an operator or an external scheduler, submits in
// queue mode.
outcome, err := ex.Run(func() error { return runCycle(ctx) })
if err != nil {
	logger.Error("poll failed", "err", err)
	os.Exit(1)
}
switch outcome {
case scheduler.OutcomeQueued, scheduler.OutcomeDiscarded:
	os.Exit(0)
}
```

`OutcomeQueued` and `OutcomeDiscarded` are success for the requesting process, so it can exit 0. See `Outcome` for result handling and `Error.Unwrap` for the causes of a file error.

`Pending` reports the queued request count. For holder diagnostics, call `ReadHolder(root, scheduler.ExclusiveLockName)`.

## Counter file failures and panics

`Exclusive` normally decides each start inside a transaction on `cycle.queued`. `Outcome` says how a file failure shows in the result. This is what each failure and each panic does:

- When the transaction fails before the decision, the call probes the cycle lock alone. A failed probe returns `OutcomeNone`. A busy lock returns `OutcomeSkipped` from `RunOrSkip` and `OutcomeNone` from `Run`, which cannot record the request. A call that takes the lock reads the gate, then calls the job or returns `OutcomeGated`.
- When the clear at the start fails, the call still calls the job. Old requests can stay in the file, or the failed write can leave the count incomplete. When the write that records a request fails, the call returns `OutcomeNone`.
- When the transaction after the job fails before it reads a count, the holder releases the cycle lock without changing the counter. Every request still recorded, including one recorded before that release, stays pending for a later call. When the write that takes a rerun fails, the job is not called for that rerun.
- When a panic unwinds the call, the call releases any cycle lock it still holds before the panic reaches your code. A panic in the job makes no further counter update. After a failed rerun write, or a panic in your log handler between a decided start and its job, the call tries to leave at least one request queued.
- A restore that fails can lose that request. On an ordinary return, its error joins the call's error.

## Deferral rules

Two rules are deliberate. A request a rule defers stays in the counter file.

- See `WithGate` for when a closed gate defers a rerun.
- One holder runs at most 8 queued reruns per acquisition. Past that cap it stops and defers the rest.

## Log lines

Set the logger with `WithLogger`. The message is a name that never changes with the case, so an alert rule can match it. A new name for a line is listed in [Upgrading](migrating.md). The field `detail` says what the line means for you, where the name does not say it.

Every attribute added by `Exclusive` but `detail` is an integer. `pending` is the new count when `Run` records a request, and the count read from the counter file otherwise. `capacity` is the queue capacity in effect, `cap` is the rerun cap, and `attempt` numbers the reruns from 1. When your log handler panics on either line logged just before the job is called, that job is not called.

| Line | Level | When |
| --- | --- | --- |
| `scheduler.run.queued` | INFO | A `Run` call decided `OutcomeQueued` |
| `scheduler.run.discarded` | INFO | A `Run` call decided `OutcomeDiscarded` |
| `scheduler.run.skipped` | WARN | A `RunOrSkip` call decided `OutcomeSkipped` |
| `scheduler.queue.started` | INFO | The holder took a queued request and is about to call the job |
| `scheduler.queue.cleared` | WARN | A call that just took the lock cleared a positive count and is about to call the job |
| `scheduler.queue.capped` | WARN | The holder reached the rerun cap with requests still queued |
| `scheduler.run.gated` | INFO | A call decided `OutcomeGated` |
| `scheduler.queue.gated` | INFO | The holder had rerun budget left and found requests queued at a closed gate |

## Custom coalescing state

Use `SlotFile` to share your own coalescing payload across processes, when your state needs more than a count. `SlotFile` and `SlotFile.Mutate` say how a transaction locks the file, what your function gets, how your parser reads damaged bytes, the size limit and the errors. What the bytes mean, how concurrent requests merge and when a request counts as served are your policy.
