#!/usr/bin/env bash
# Runs an image as it is shipped against a DNS server and checks its queries: smoke-test.sh <image>
set -euo pipefail

image=$1
network=smoke-test
corefile=$(mktemp)
chmod a+r "$corefile" # CoreDNS runs as another user
cat > "$corefile" << 'EOF'
. {
  log
  hosts {
    192.0.2.10 cached.example.com
  }
}
EOF

cleanup() {
  local rc=$?
  if [ "$rc" -ne 0 ]; then
    docker logs dns || true
    docker logs service || true
  fi
  docker rm -f service dns > /dev/null 2>&1 || true
  docker network rm "$network" > /dev/null 2>&1 || true
  rm -f "$corefile"
  exit "$rc"
}
trap cleanup EXIT

fail() {
  echo "::error::$*"
  exit 1
}

# start_dns <address>: starts the DNS server, which logs every query
start_dns() {
  docker rm -f dns > /dev/null 2>&1 || true
  docker run -d --name dns --network "$network" --ip "$1" -v "$corefile:/Corefile:ro" \
    coredns/coredns:1.15.0 -conf /Corefile > /dev/null
}

# wait_for_queries <count>: waits until the DNS server has answered that many queries for the domain
wait_for_queries() {
  local count=0
  for _ in $(seq 30); do
    count=$(docker logs dns 2>&1 | grep -c '"A IN cached.example.com. .* NOERROR ' || true)
    if [ "$count" -ge "$1" ]; then return; fi
    sleep 1
  done
  fail "DNS server got $count queries instead of $1"
}

docker network create --subnet 172.30.99.0/24 "$network" > /dev/null

echo "Refresh the domain through the service name of the DNS server"
start_dns 172.30.99.10
docker run -d --name service --network "$network" \
  -e DCR.RESOLVER=dns -e DCR.START=10s -e DCR.REFRESH=1s -e DCR.VERBOSE=true \
  -e 'DCR.DOMAINS[0]=cached.example.com' "$image" > /dev/null
wait_for_queries 3

echo "Follow the DNS server to another address"
start_dns 172.30.99.20
wait_for_queries 3

echo "Stop on SIGTERM"
docker stop -t 10 service > /dev/null
code=$(docker inspect --format '{{.State.ExitCode}}' service)
[ "$code" = 0 ] || fail "exit code $code after SIGTERM"
