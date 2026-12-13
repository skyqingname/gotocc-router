# Completed video downloads

Save a copy after generation. A completed task records successful delivery
verification at settlement. Providers can later stop serving the file.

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
