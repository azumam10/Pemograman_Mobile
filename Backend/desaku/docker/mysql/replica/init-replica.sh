#!/bin/bash
# Jalan sekali saat database replica pertama kali dibuat.
set -euo pipefail

echo "Menunggu master (${DB_MASTER_HOST}) siap..."
ok=0
for i in $(seq 1 90); do
  if MYSQL_PWD="${REPL_PASSWORD}" mysql -h"${DB_MASTER_HOST}" -u"${REPL_USER}" -e "SELECT 1" >/dev/null 2>&1; then
    ok=1; break
  fi
  sleep 2
done
[ "$ok" = "1" ] || { echo "Master tidak bisa dihubungi, replikasi gagal diatur"; exit 1; }

export MYSQL_PWD="${MYSQL_ROOT_PASSWORD}"
mysql -uroot <<EOSQL
STOP REPLICA;
RESET REPLICA ALL;
-- Samakan titik awal dengan master (lihat init-master.sh)
RESET BINARY LOGS AND GTIDS;
CHANGE REPLICATION SOURCE TO
    SOURCE_HOST='${DB_MASTER_HOST}',
    SOURCE_PORT=3306,
    SOURCE_USER='${REPL_USER}',
    SOURCE_PASSWORD='${REPL_PASSWORD}',
    SOURCE_SSL=1,
    SOURCE_AUTO_POSITION=1;
START REPLICA;
-- PERSIST = tetap aktif setelah container restart
SET PERSIST read_only = ON;
SET PERSIST super_read_only = ON;
EOSQL
echo "Replikasi diatur. Cek: bin/replica-status"
