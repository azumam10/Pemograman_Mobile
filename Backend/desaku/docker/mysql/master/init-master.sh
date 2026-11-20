#!/bin/bash
# Jalan sekali saat database master pertama kali dibuat.
set -euo pipefail
export MYSQL_PWD="${MYSQL_ROOT_PASSWORD}"

mysql -uroot <<EOSQL
CREATE USER IF NOT EXISTS '${REPL_USER}'@'%' IDENTIFIED BY '${REPL_PASSWORD}';
GRANT REPLICATION SLAVE ON *.* TO '${REPL_USER}'@'%';
-- Kosongkan riwayat GTID dari proses inisialisasi. Replica membuat data awalnya
-- sendiri, jadi hanya perubahan SESUDAH ini (migrasi, data) yang direplikasi.
RESET BINARY LOGS AND GTIDS;
EOSQL
