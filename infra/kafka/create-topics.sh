#!/usr/bin/env sh
set -eu

# Идемпотентное создание и обновление конфигов Kafka-топиков из предрендеренного файла.
# В реальных проектах артефакт рендерится на этапе CI/CD или управляется Terraform/Strimzi,
# чтобы внутри рантайм-/init-контейнера не было лишних утилит и парсеров.

BOOTSTRAP_SERVERS="${KAFKA_BOOTSTRAP_SERVERS:-kafka:29092}"
TOPICS_FILE="${TOPICS_FILE:-/etc/kafka-init/.topics.generated}"

KAFKA_BIN_DIR="${KAFKA_BIN_DIR:-/opt/kafka/bin}"
KAFKA_TOPICS_BIN="${KAFKA_TOPICS_BIN:-$KAFKA_BIN_DIR/kafka-topics.sh}"
KAFKA_CONFIGS_BIN="${KAFKA_CONFIGS_BIN:-$KAFKA_BIN_DIR/kafka-configs.sh}"

[ -x "$KAFKA_TOPICS_BIN" ] || { echo "ERROR: missing $KAFKA_TOPICS_BIN" >&2; exit 1; }
[ -x "$KAFKA_CONFIGS_BIN" ] || { echo "ERROR: missing $KAFKA_CONFIGS_BIN" >&2; exit 1; }
[ -f "$TOPICS_FILE" ] || { echo "ERROR: missing $TOPICS_FILE (run 'make kafka-render-topics')" >&2; exit 1; }

echo "Waiting for Kafka broker at ${BOOTSTRAP_SERVERS}..."
i=0
until "$KAFKA_TOPICS_BIN" --bootstrap-server "$BOOTSTRAP_SERVERS" --list >/dev/null 2>&1; do
  i=$((i + 1))
  if [ "$i" -ge 30 ]; then
    echo "ERROR: Kafka is not reachable after 30 attempts" >&2
    exit 1
  fi
  sleep 2
done

existing="$("$KAFKA_TOPICS_BIN" --bootstrap-server "$BOOTSTRAP_SERVERS" --list)"

while IFS='|' read -r name parts repl cfg; do
  [ -n "$name" ] || continue

  if printf '%s\n' "$existing" | grep -qx "$name"; then
    echo "Topic '$name' exists, updating configs..."
    if [ -n "$cfg" ]; then
      "$KAFKA_CONFIGS_BIN" \
        --bootstrap-server "$BOOTSTRAP_SERVERS" \
        --entity-type topics \
        --entity-name "$name" \
        --alter \
        --add-config "$cfg"
    fi
  else
    echo "Creating topic '$name' (partitions=$parts, replication=$repl)..."
    set -- --bootstrap-server "$BOOTSTRAP_SERVERS" --create --topic "$name" --partitions "$parts" --replication-factor "$repl"
    if [ -n "$cfg" ]; then
      old_ifs="$IFS"
      IFS=','
      for kv in $cfg; do
        IFS="$old_ifs"
        set -- "$@" --config "$kv"
      done
      IFS="$old_ifs"
    fi
    "$KAFKA_TOPICS_BIN" "$@"
  fi
done < "$TOPICS_FILE"

echo "Kafka topics initialization completed."
