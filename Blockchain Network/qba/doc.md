# Circular QBA orderer consensus plugin

The plugin replaces the pluggable consensus of a Hyperledger Fabric 1.4 orderer with the circular QBA
protocol. One orderer node runs one instance of the plugin; the five orderers in the deployment agree on
batches of pending transactions.

## Baseline

Fabric v1.4.4, commit 7917a40ff6f694b34c971b1f8285de8b1ac39777. Three Fabric files outside this directory
are patched, and the patch is kept here as `Fabric_three_files.patch`:

| File | Change |
| --- | --- |
| `common/tools/configtxgen/encoder/encoder.go` | adds the constant `ConsensusTypeQBA = "qba"` |
| `common/tools/configtxgen/localconfig/config.go` | accepts the orderer type `qba` |
| `orderer/common/server/main.go` | registers the consenter for the `qba` type |

## Configuration

The node identity, the peer table and the listen port come from the environment: `PBFT_NODE_ID`,
`PBFT_NODE_TABLE` and `PBFT_LISTEN_PORT`. The names are inherited from the PBFT plugin that this plugin
replaced. `QBA_LOG_KEYS=1` re-enables the log lines that would print restored key material; leave it unset.

## Files

| Path | Role |
| --- | --- |
| `chain.go`, `consensus.go`, `consenter.go` | glue between the Fabric consensus interface and the node |
| `cmd/cmd.go` | reads the environment and builds the node identity table |
| `message/` | message buffers, digest and signature helpers |
| `node/node.go`, `node/round.go` | node state and the round lifecycle |
| `node/qbasend1.go`, `node/qbasend2.go`, `node/qbaforward.go`, `node/qbaverify.go`, `node/qbacommit.go` | the signed steps of one gathering lap |
| `node/request.go`, `node/reply.go`, `node/boradcast.go`, `node/execute.go`, `node/decide.go` | ordering, the deterministic decision and the block write |
| `node/faultinject.go`, `node/admin.go` | fault-injection switches used by the adversarial trials |
| `node/trace.go` | per-round trace, consumed by the replay web page |
| `server/` | HTTP and message plumbing between orderer nodes |
| `node/*_test.go` | unit tests over the round, the tally, the binding and the fault paths |

## Signature and key use

Every message that carries an order or a gathering update is signed with a one-time universal-hash
signature whose key triple is drawn from the local key pool and consumed once. The certificate authority
plays the verifier role in each three-party instance; see the paper for the trust model, which assumes an
honest and available CA.

## Adversarial trials

`node/faultinject.go` exposes the two fault classes used in the paper, a backup that alters the segment it
forwards and a primary that signs a different value for each backup. The fault mode is selected through the
admin endpoints in `node/admin.go` and is reported in the trace. A round carries a bounded number of
attempts; when they are used up the batch is dropped and the key window advances.
