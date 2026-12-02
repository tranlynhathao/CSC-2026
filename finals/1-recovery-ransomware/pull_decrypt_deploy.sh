#!/bin/sh
FLAG='CSCV2026{1s_7h15_h4rd_3n0ugh_1081b3dea8d03248f94ec69a6a6778ce}'

awk -F'"' '/^"/{h=$2} /path:/{print h, $2}' team02-ransom-inventory.yaml | while read h f; do
    d="stage/root@$h$(dirname "$f")"
    mkdir -p "$d"
    scp "root@$h:$f" "$d/"
    printf '%s\n' "$FLAG" | ./gdb "$d/$(basename "$f")"
    scp "$d/$(basename "$f")" "root@$h:$f"
done
