#!/usr/bin/env bash
set -euo pipefail
: "${KUBECONFIG:?set a dedicated reader kubeconfig}"
k=(kubectl --request-timeout=10s -n sentinel-demo)
pod=misconfigured-worker
if [[ $# == 1 ]]; then
  status=$(cat "$1")
else
  status=$("${k[@]}" get pod "$pod" -o json)
fi
uid=$(jq -er '.metadata.uid' <<<"$status")
container=$(jq -ce '.status.containerStatuses[] | select(.name=="misconfigured-worker")' <<<"$status")
reason=$(jq -r '.state.waiting.reason // "unknown"' <<<"$container")
exit_code=$(jq '.lastState.terminated.exitCode' <<<"$container")
termination_marker=$(jq '.lastState.terminated.message == "startup: QUEUE_URL is required"' <<<"$container")
events=$("${k[@]}" get events --field-selector "involvedObject.uid=$uid" -o json)
log_args=(logs "$pod" -c misconfigured-worker --tail=20 --limit-bytes=2048)
logs=$("${k[@]}" "${log_args[@]}" --previous) || logs=""
if ! grep -Fxq 'startup: QUEUE_URL is required' <<<"$logs"; then
  logs=$("${k[@]}" "${log_args[@]}") || logs=""
fi
marker=false
if grep -Fxq 'startup: QUEUE_URL is required' <<<"$logs"; then marker=true; fi
backoff=$(jq 'any(.items[]; .reason=="BackOff")' <<<"$events")
finding="Insufficient evidence. Escalate to an operator."
if [[ $reason == CrashLoopBackOff && $exit_code == 78 && ( $marker == true || $termination_marker == true ) && $backoff == true ]]; then
  finding="Startup failed because QUEUE_URL is missing. Review the workload configuration before restarting."
fi
jq -n --arg uid "$uid" --arg reason "$reason" --arg finding "$finding" --argjson code "$exit_code" --argjson backoff "$backoff" --argjson marker "$marker" --argjson termination "$termination_marker" \
  '{pod:"misconfigured-worker",pod_uid:$uid,waiting_reason:$reason,previous_exit_code:$code,backoff_event:$backoff,missing_queue_log:$marker,missing_queue_termination_message:$termination,finding:$finding}'
