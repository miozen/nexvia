#!/bin/bash
# Invoked by an independent Windows wsl.exe process, not by the AI terminal.
set -euo pipefail
[[ $# == 2 && $1 == nexvia-base09-* && -d $2 ]] || exit 2
container=$1
out=$2
begin=$(date +%s)
while :; do
    if [[ -s $out/longstable.exit ]]; then
        read -r code < "$out/longstable.exit"
        [[ $code =~ ^[0-9]+$ ]] || exit 2
        exit "$code"
    fi
    state=$(docker inspect --format '{{.State.Status}} {{.State.ExitCode}} {{.State.OOMKilled}}' "$container") || exit 3
    if [[ $state != running\ * ]]; then
        printf '%s container_interrupted: %s\n' "$(date -u -Is)" "$state" >> "$out/keeper-events.log"
        exit 3
    fi
    # A killed or stalled monitor can leave QEMU running. Preserve the
    # original observations and report the infrastructure interruption.
    if [[ -e $out/longstable.jsonl ]]; then
        last=$(stat -c %Y "$out/longstable.jsonl")
    else
        last=$begin
    fi
    if (( $(date +%s)-last>360 )); then
        printf '%s monitor_stalled last_write=%s\n' "$(date -u -Is)" "$last" >> "$out/keeper-events.log"
        exit 3
    fi
    sleep 10
done
