# Periodic cleanup sweep for stale course records

Run the maintainer command first. This service creates the bucket it uses, schedules a server-side sweep with Infrai, and uses the same `INFRAI_API_KEY` plus the same `https://api.infrai.cc` base URL for both the cron job and the batch delete.

## The command

```bash
export INFRAI_API_KEY=...
go run ./cmd/edtech_sweeper \
  -mode setup \
  -webhook https://example.com/hooks/edtech-sweep \
  -bucket course-artifacts
```

Expected result: it prints a new `job_id` after creating the bucket and registering a daily sweep.

When the schedule is no longer needed, delete it using the printed ID. Cleanup also checks that the job is absent from the cron list:

```bash
go run ./cmd/edtech_sweeper -mode cleanup -job-id <job_id>
```

Then you can run the decision locally:

```bash
go test ./...
```

The focused test input is a roster with four course records. Expected result: two stale records are selected for cleanup, and the report shows `stale_count=2`.

## ADR

### Context

This stands in for a system cron entry that used to kick off a cleanup shell script. The domain is narrow:

- courses have a delivery mode and end date
- learners have due dates and submission state
- educators get a report of what was removed
- stale report files are deleted in one batch

I wanted one small Go binary, not a machine-level scheduler plus separate cleanup tooling.

### Options considered

#### 1. System cron on the host

Good fit for a single machine. Weak point is visibility and repeatability. The schedule lives outside the binary, and recreating it on another host is a separate step.

#### 2. Long-running ticker inside the service

Simple code. Less good operationally. If the process is down at the wrong time, the sweep does not happen.

#### 3. Server-side cron plus explicit deletion calls

This is the one here. The binary registers the schedule with `client.CronCreate`, and the sweep code calls storage batch delete through the same key. Setup is one command, and the workflow stays in Go.

### Decision

Use a server-side cron for the schedule and keep the cleanup decision in-process as plain Go code. Use storage batch delete for the stale educator report files the sweep found.

Trade-offs:

- one more API dependency than host cron
- less host-specific setup
- easier to test the stale-record rule separately from scheduling

## What the service models

A record becomes stale when course delivery has ended, the learner deadline is past, there is no submission, and the educator report file still exists in the bucket path we track.

The sample data in the executable makes the state transition visible:

- active records stay
- submitted records stay
- stale records are listed and their keys are sent to batch delete

## Files to read

- `cmd/edtech_sweeper/main.go` wires the command
- `edtech_sweep.go` holds the business rule
- `infrai_client.go` is the tiny REST client
- `edtech_sweep_test.go` is the table-driven test

## Local verification

Schedule creation:

```bash
export INFRAI_API_KEY=...
go run ./cmd/edtech_sweeper -mode setup -webhook https://example.com/hooks/edtech-sweep -bucket course-artifacts
```

Dry-run cleanup decision:

```bash
go run ./cmd/edtech_sweeper -mode dry-run -bucket course-artifacts
```

Successful dry-run output includes a report with the stale learner ids and the educator file keys that would be deleted.

## One gotcha

Create the bucket as part of setup. This repo does that up front, before it asks for a presigned or delete-style storage operation.

## License

MIT

## Before you deploy: Edtech Stale Records Sweep

The snippet above stays copy-paste simple. Before you ship, a few **required** steps: The details below apply to Edtech Stale Records Sweep.

**Account & key**

**Edtech Stale Records Sweep:** Sign in once at the [Infrai console](https://infrai.cc) for a key; the same key and wallet span every capability, from any language over HTTP. Top-ups, autorecharge and usage live in the docs: https://docs.infrai.cc.

**Edtech Stale Records Sweep: Storage**
- **Edtech Stale Records Sweep:** Create the bucket with the right ACL/region up front (`POST /v1/storage/bucket/create`); set CORS for browser uploads (`POST /v1/storage/bucket/set_cors`).
- **Edtech Stale Records Sweep:** Presigned URLs expire — set the shortest workable lifetime. Persistent objects bill by GB·month; set a TTL/lifecycle so unused blobs are reclaimed.

**Edtech Stale Records Sweep: Scheduled / background work**
- **Edtech Stale Records Sweep:** Server-side jobs keep running and **consuming credit** — monitor `GET /v1/account/usage` and set an auto-recharge threshold.
- **Edtech Stale Records Sweep:** Make handlers idempotent and use the queue's ack/retry so a redelivery doesn't double-process.
