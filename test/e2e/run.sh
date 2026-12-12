#!/usr/bin/env bash
# End-to-end test in the current kube context (e.g. minikube): free5gc core + free5gc-mcp sidecar,
# once with NRF OAuth2 disabled (plus the functional test on real resources) and once enabled. Images free5gc-core:e2e and free5gc-mcp:e2e must
# already be in the cluster (make e2e-images). Reports are written to test/e2e/out/.
set -euo pipefail

HERE=$(cd "$(dirname "$0")" && pwd)
NS=free5gc-e2e
OUT="$HERE/out"
LOCAL_PORT=${LOCAL_PORT:-19900}
MODES=${MODES:-"off on"}
mkdir -p "$OUT"

kubectl apply -f "$HERE/free5gc-core.yaml" >/dev/null
kubectl -n "$NS" get secret free5gc-mcp-auth >/dev/null 2>&1 ||
  kubectl -n "$NS" create secret generic free5gc-mcp-auth --from-literal=token="$(openssl rand -hex 32)" >/dev/null
TOKEN=$(kubectl -n "$NS" get secret free5gc-mcp-auth -o jsonpath='{.data.token}' | base64 -d)

wait_core() {
  kubectl -n "$NS" rollout status deploy/free5gc-core --timeout=240s >/dev/null
  for _ in $(seq 120); do
    kubectl -n "$NS" logs deploy/free5gc-core -c core 2>/dev/null | grep -q "free5gc core started" && break
    sleep 2
  done
  sleep 8 # NF registration with the NRF
}

rc=0
for mode in $MODES; do
  oauth=false; [ "$mode" = on ] && oauth=true
  echo "=== OAuth2 $mode"
  kubectl -n "$NS" set env deploy/free5gc-core -c core F5GC_OAUTH=$oauth >/dev/null
  kubectl -n "$NS" set env deploy/free5gc-core -c mcp OAUTH_ENABLED=$oauth >/dev/null
  wait_core
  kubectl -n "$NS" exec deploy/free5gc-core -c mongo -- mongosh --quiet free5gc --eval "$(cat "$HERE/seed.js")"

  kubectl -n "$NS" port-forward svc/free5gc-mcp "$LOCAL_PORT:9000" >/dev/null 2>&1 &
  pf=$!
  sleep 3
  curl -s -o /dev/null -w "unauthenticated /mcp -> %{http_code}\n" -X POST "http://127.0.0.1:$LOCAL_PORT/mcp" -d '{}'
  python3 "$HERE/e2e.py" --url "http://127.0.0.1:$LOCAL_PORT/mcp" --token "$TOKEN" --mode "$mode" \
    --out "$OUT/e2e-oauth-$mode.md" || rc=1
  if [ "$mode" = off ]; then
    python3 "$HERE/functional.py" --url "http://127.0.0.1:$LOCAL_PORT/mcp" --token "$TOKEN" --namespace "$NS" \
      --out "$OUT/functional.md" || rc=1
  fi
  kill "$pf" 2>/dev/null || true
  kubectl -n "$NS" logs deploy/free5gc-core -c core > "$OUT/core-oauth-$mode.log" 2>&1 || true
  kubectl -n "$NS" logs deploy/free5gc-core -c mcp > "$OUT/mcp-oauth-$mode.log" 2>&1 || true
done
exit $rc
