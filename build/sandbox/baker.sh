#!/bin/sh
# Activates the protocol on a fresh bakingbad/sandboxed-node and bakes blocks
# with the bootstrap accounts. Runs in the tezos/tezos image of the same Octez
# version, which ships octez-client, the bakers and the sandbox parameters of
# every active protocol. Safe to restart: the protocol is activated only while
# the chain is still at genesis.
#
# All keys are the public, well-known Tezos sandbox keys (Octez tezt/lib_tezos
# constant.ml and account.ml); the activator key is the genesis key hard-coded
# in the node's sandbox.json.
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
if [ "$level" = "0" ]; then
    # the stock sandbox parameters bake a block every second
    parameters="$BASE_DIR/parameters.json"
    sed "s/\"minimal_block_delay\": *\"[0-9]*\"/\"minimal_block_delay\": \"$BLOCK_TIME\"/" \
        "$PROTOCOL_PARAMETERS" > "$parameters"
    echo "Activating protocol $PROTOCOL, block time ${BLOCK_TIME}s"
    client -block genesis activate protocol "$PROTOCOL" \
        with fitness 1 and key activator and parameters "$parameters"
else
    echo "Chain is at level $level, protocol already activated"
fi

echo "Starting baker"
# protocol-agnostic baker: follows protocol switches by itself
exec octez-baker --base-dir "$BASE_DIR" --endpoint "$NODE_URI" \
    run remotely bootstrap1 bootstrap2 bootstrap3 bootstrap4 bootstrap5 \
    --liquidity-baking-toggle-vote pass --without-dal
