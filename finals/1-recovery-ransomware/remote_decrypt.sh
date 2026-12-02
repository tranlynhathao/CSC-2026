#!/bin/sh
FLAG='CSCV2026{1s_7h15_h4rd_3n0ugh_1081b3dea8d03248f94ec69a6a6778ce}'

# The six root passwords came from the organisers' team sheet and are not kept here.
# Export them before running, e.g. PASS_102=... PASS_103=... (last octet of the host).
pass() {
    var="PASS_${1##*.}"
    eval "printf '%s\n' \"\${$var:?set $var}\""
}

awk -F'"' '/^"/{h=$2} /path:/{print h, $2}' team02-ransom-inventory.yaml | while read h f; do
    sshpass -p "$(pass "$h")" ssh -n root@"$h" "head -c8 '$f' | grep -q CSCV2026 && printf '%s\n' '$FLAG' | /opt/debug/gdb '$f'"
done
