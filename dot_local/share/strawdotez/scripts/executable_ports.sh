#!/usr/bin/env bash
# desc.pt: Portas abertas e quem escuta nelas
# desc.en: Listening ports and who is on them
set -u
if command -v ss >/dev/null 2>&1; then ss -tuln
elif command -v netstat >/dev/null 2>&1; then netstat -tuln
else echo "ss/netstat not found (install iproute2 or net-tools)" >&2; exit 1
fi
