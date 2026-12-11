#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
mkdir -p artifacts
run=$(mktemp -d "$PWD/artifacts/run-XXXXXXXX")
cluster="kubewick-$(basename "$run" | tr '[:upper:]' '[:lower:]')"
export KUBECONFIG="$run/admin"
node=kindest/node@sha256:a1ed56cfb0e7b93589bdf97c8cd566405a265939e3620fc4f5de89adff580ae5
image="kubewick-worker:$cluster"
kind create cluster --name "$cluster" --image "$node" --kubeconfig "$KUBECONFIG" --wait 120s
cleanup() {
  kind delete cluster --name "$cluster" --kubeconfig "$KUBECONFIG"
  rm -f "$run/admin" "$run/reader" "$run/worker"
  docker image rm "$image" >/dev/null 2>&1 || true
}
trap cleanup EXIT
arch=$(kubectl get nodes -o jsonpath='{.items[0].status.nodeInfo.architecture}')
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -o "$run/worker" ./examples/worker
tar -C "$run" -cf - worker | docker import - "$image"
kind load docker-image "$image" --name "$cluster"
kubectl create namespace sentinel-demo
kubectl apply -f deploy/rbac/read-only.yaml
kubectl -n sentinel-demo run misconfigured-worker --image="$image" --image-pull-policy=Never --restart=Always --command -- /worker
# Build a fresh reader config containing only server trust and a short-lived token.
kubectl config view --raw --minify -o json | jq --rawfile token <(kubectl -n sentinel-demo create token sentinel-reader --duration=10m) \
  '.users=[{name:"reader",user:{token:($token|rtrimstr("\n"))}}] | .contexts[0].context.user="reader"' > "$run/reader"
reader=(kubectl --kubeconfig "$run/reader" -n sentinel-demo)
for check in 'create pods' 'get secrets' 'create pods/exec' 'get pods -n default'; do
  if [[ $("${reader[@]}" auth can-i $check) != no ]]; then exit 1; fi
done
"${reader[@]}" wait pod/misconfigured-worker --for='jsonpath={.status.containerStatuses[0].state.waiting.reason}=CrashLoopBackOff' --timeout=180s -o json > "$run/crash.json"
for attempt in {1..15}; do
  if KUBECONFIG="$run/reader" bash scripts/triage.sh "$run/crash.json" > "$run/report.tmp" && jq -e '.finding | startswith("Startup failed")' "$run/report.tmp" >/dev/null; then
    mv "$run/report.tmp" "$run/report.json"
    cat "$run/report.json"
    echo "Report saved to $run/report.json"
    exit 0
  fi
  sleep 2
done
echo "Diagnosis did not verify" >&2
exit 1
