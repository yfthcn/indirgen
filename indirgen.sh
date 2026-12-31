#!/bin/sh
# İndirgen'i başlat ve durdur: "indirgen install" ile kurulan systemd
# kullanıcı servisini yönetir.
#
#   ./indirgen.sh            çalışıyorsa durdurur, durmuşsa başlatır
#   ./indirgen.sh start      başlatır, arayüz yanıt verene kadar bekler
#   ./indirgen.sh stop       durdurur
#   ./indirgen.sh restart    yeniden başlatır
#   ./indirgen.sh status     çalışıyor mu (durmuşsa çıkış kodu 3)
#   ./indirgen.sh open       arayüzü tarayıcıda açar
#   ./indirgen.sh logs       kayıtları canlı izler (Ctrl+C ile çık)
set -eu

unit=indirgen.service
# shortcut: the default address; a listen address changed in Settings is not
# read from config.json, upgrade when that is needed.
url=http://127.0.0.1:8899

say() { printf '  %s\n' "$*"; }
die() { printf '  indirgen.sh: %s\n' "$*" >&2; exit 1; }

# The installed program; the one on PATH when it lives elsewhere.
app() {
  if [ -x "$HOME/.local/bin/indirgen" ]; then
    "$HOME/.local/bin/indirgen" "$@"
  else
    indirgen "$@"
  fi
}

running() { systemctl --user is-active --quiet "$unit"; }

need_unit() {
  [ "$(systemctl --user show -p LoadState --value "$unit" 2>/dev/null || true)" = loaded ] && return 0
  say "İndirgen servisi kurulu değil. Kurmak için:"
  say "  indirgen install      (derlediğin programla: ./indirgen install)"
  exit 1
}

wait_healthy() {
  i=0
  while [ "$i" -lt 30 ]; do
    if app health >/dev/null 2>&1; then
      say "İndirgen çalışıyor: $url"
      return 0
    fi
    i=$((i + 1))
    sleep 1
  done
  die "servis başladı ama $url yanıt vermiyor; kayıtlar için: $0 logs"
}

cmd_start() {
  need_unit
  if running; then
    say "İndirgen zaten çalışıyor: $url"
    return 0
  fi
  say "İndirgen başlatılıyor…"
  systemctl --user start "$unit"
  wait_healthy
}

cmd_stop() {
  need_unit
  if ! running; then
    say "İndirgen zaten durmuş."
    return 0
  fi
  systemctl --user stop "$unit"
  say "İndirgen durduruldu."
}

cmd_restart() {
  need_unit
  say "İndirgen yeniden başlatılıyor…"
  systemctl --user restart "$unit"
  wait_healthy
}

cmd_status() {
  need_unit
  if running; then
    say "İndirgen çalışıyor: $url"
  else
    say "İndirgen durmuş. Başlatmak için: $0 start"
    exit 3
  fi
}

case "${1:-}" in
  "")
    need_unit
    if running; then cmd_stop; else cmd_start; fi
    ;;
  start) cmd_start ;;
  stop) cmd_stop ;;
  restart) cmd_restart ;;
  status) cmd_status ;;
  open) xdg-open "$url" ;;
  logs) exec journalctl --user -u "$unit" -f ;;
  *)
    printf '  Kullanım: %s [start|stop|restart|status|open|logs]\n' "$0" >&2
    exit 2
    ;;
esac
