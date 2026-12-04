#!/bin/sh
# Activates the protocol on a fresh sandbox node, then bakes with the
# bootstrap accounts. All keys are the well-known public sandbox keys.
set -eu

NODE_URI=${NODE_URI:-http://sandbox:8732}
PROTOCOL=${PROTOCOL:-PtUSHuaiA2pg9vB3Lruk6qkuvu55J41qxECxUuNRXj3HDFmykQy}
PROTOCOL_PARAMETERS=${PROTOCOL_PARAMETERS:-/usr/local/share/tezos/026-PtUSHuai-parameters/sandbox-parameters.json}
BLOCK_TIME=${BLOCK_TIME:-4}
BASE_DIR=${BASE_DIR:-/tmp/octez-client}

client() {
    octez-client --base-dir "$BASE_DIR" --endpoint "$NODE_URI" "$@"
}

mkdir -p "$BASE_DIR"

echo "Waiting for node at $NODE_URI..."
until client rpc get /chains/main/blocks/head/header >/dev/null 2>&1; do
    sleep 1
done

client import secret key activator unencrypted:edsk31vznjHSSpGExDMHYASz45VZqXN4DPxvsa4hAyY8dHM28cZzp6 --force >/dev/null
client import secret key bootstrap1 unencrypted:edsk3gUfUPyBSfrS9CCgmCiQsTCHGkviBDusMxDJstFtojtc1zcpsh --force >/dev/null
client import secret key bootstrap2 unencrypted:edsk39qAm1fiMjgmPkw1EgQYkMzkJezLNewd7PLNHTkr6w9XA2zdfo --force >/dev/null
client import secret key bootstrap3 unencrypted:edsk4ArLQgBTLWG5FJmnGnT689VKoqhXwmDPBuGx3z4cvwU9MmrPZZ --force >/dev/null
client import secret key bootstrap4 unencrypted:edsk2uqQB9AY4FvioK2YMdfmyMrer5R8mGFyuaLLFfSRo8EoyNdht3 --force >/dev/null
client import secret key bootstrap5 unencrypted:edsk4QLrcijEffxV31gGdN2HU7UpyJjA8drFoNcmnB28n89YjPNRFm --force >/dev/null

level=$(client rpc get /chains/main/blocks/head/header | sed -n 's/.*"level": *\([0-9]*\).*/\1/p')
[ -n "$level" ] || { echo "Cannot read head level from $NODE_URI" >&2; exit 1; }
if [ "$level" = "0" ]; then
    parameters="$BASE_DIR/parameters.json"
    sed "s/\"minimal_block_delay\": *\"[0-9]*\"/\"minimal_block_delay\": \"$BLOCK_TIME\"/" \
        "$PROTOCOL_PARAMETERS" > "$parameters"
    grep -q "\"minimal_block_delay\": *\"$BLOCK_TIME\"" "$parameters" \
        || { echo "Cannot set minimal_block_delay in $PROTOCOL_PARAMETERS" >&2; exit 1; }
    echo "Activating protocol $PROTOCOL, block time ${BLOCK_TIME}s"
    client -block genesis activate protocol "$PROTOCOL" \
        with fitness 1 and key activator and parameters "$parameters"
else
    echo "Chain is at level $level, protocol already activated"
fi

echo "Starting baker"
exec octez-baker --base-dir "$BASE_DIR" --endpoint "$NODE_URI" \
    run remotely bootstrap1 bootstrap2 bootstrap3 bootstrap4 bootstrap5 \
    --liquidity-baking-toggle-vote pass --without-dal
