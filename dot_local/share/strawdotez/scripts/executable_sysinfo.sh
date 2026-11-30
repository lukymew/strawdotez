#!/usr/bin/env bash
# desc.pt: Resumo do sistema (sistema, memória, disco, uptime)
# desc.en: System summary (OS, memory, disk, uptime)
set -u
os="$(sed -n 's/^PRETTY_NAME=//p' /etc/os-release 2>/dev/null | tr -d '"')"
printf 'OS:       %s\n' "${os:-$(uname -o 2>/dev/null || uname -s)}"
printf 'Kernel:   %s (%s)\n' "$(uname -r)" "$(uname -m)"
printf 'CPU:      %s cores\n' "$(nproc 2>/dev/null || echo ?)"
awk '/MemTotal/ {t=$2} /MemAvailable/ {a=$2} END { if (t) printf "Memória:  %d MB livres de %d MB\n", a/1024, t/1024 }' /proc/meminfo 2>/dev/null
printf 'Disco:    %s\n' "$(df -h "$HOME" 2>/dev/null | awk 'NR==2 { print $4 " livres de " $2 " (" $5 " usado)" }')"
printf 'Uptime:   %s\n' "$(uptime -p 2>/dev/null || uptime)"
printf 'Shell:    %s\n' "${SHELL:-?}"
