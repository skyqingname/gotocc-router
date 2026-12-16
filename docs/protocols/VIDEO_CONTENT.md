# Completed video downloads

Save a copy after generation. A completed task records successful delivery
verification at settlement. Providers can later stop serving the file.

## Signed-in task center

The task owner can request `GET /api/v1/video-tasks/:id/content?delivery=browser`.
For a completed task, the gateway resolves the file with its original account.
If the provider redirects the full GET with HTTP 307 to a host-only SigV4 file
URL on the configured HTTPS storage origin, the response is JSON with a single
`download_url` and `Cache-Control: private, no-store`. The browser fetches the
file without site credentials or referrer. Treat the link as private. Anyone
holding it can read that file until it expires. Request the download again
to obtain a fresh link while the file is still available. The origin and
maximum signed lifetime (900 seconds) are set in `task-center.json`.

Other storage destinations, range requests, ordinary task downloads and
API key downloads keep using the gateway stream. The gateway only observes
status codes for responses that it fetches itself.

## Interrupted downloads

Gateway downloads stream completed files with their known byte
length. If a full GET loses its upstream connection after making progress,
the gateway can resume at the next unwritten byte. This requires an unencoded
HTTP 200 with a known length, byte range support and a strong ETag. The
gateway uses the original account and download request with `Range` and
`If-Range`. It accepts only a 206 with the same ETag, exact remaining range
and length. `video_content_resume_attempts` in `account-routing-defaults.json`
limits continuations to three by default. Client range requests are not
resumed. An unsolicited partial response cannot satisfy a full download.

If the transfer cannot finish, the gateway returns an error before sending
the body or aborts the stream if it has already started. Discard any partial
file and retry the existing download. This does not submit a generation,
change task status or trigger a new charge.

## Missing files

For an authorized GET of a completed task's content, a file response of HTTP
404 or 410 keeps that status. The API and signed-in task center return
`error.code=video_content_unavailable` and `error.retryable=false`. Stop
automatic retries. Check any saved copy before considering a new paid job.
An unknown or unauthorized task retains its usual task lookup error.

The gateway records only the status per persisted task row in process memory
for `video_content_unavailable_seconds` (300 by default, configured in
`account-routing-defaults.json`). Repeated downloads within that window skip
both the URL lookup and the file request. The task center reports
`content_available=false` during this interval. A later refresh permits a new
download attempt. Each process maintains its own entries. Restarting clears
them. Responses use `Cache-Control: no-store`.

Generation status, account binding, settlement, pre-settlement checks,
rate limits and 5xx handling are unchanged. The gateway does not mark tasks
expired from their age, retain the media or store provider URLs in this cache.
