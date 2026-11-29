# Quantum-secured token exchange on a semi-decentralised quantum blockchain

## Overview

This repository holds the software of the token-exchange application used in the paper. A Hyperledger
Fabric 1.4 permissioned ledger is driven by an orderer whose consensus plugin is replaced by the circular
QBA protocol. Ordering signatures are one-time universal-hashing quantum digital signatures (OTUH-QDS),
whose key material is produced by the deployed QKD links and consumed once per signature.

Three layers are separated on purpose. The Frontend is a Vue 3 single-page application. The Backend is a
Spring Boot service that talks to Fabric through the Java SDK. The Blockchain Network layer contains the
network configuration, the chaincode and the QBA consensus plugin.

Information-theoretic security is claimed for the quantum layers only, that is the key material and the
QDS-signed ordering messages and the consensus decisions that rest on them. The front end reaches the back
end over HTTP, and identities, endorsements, block hashing and asset custody on other chains stay with
their own mechanisms.

## Contents

```
.
|-- Frontend/                    # Vue 3 web application
|-- Backend/                     # Spring Boot service, Fabric SDK gateway
|-- Blockchain Network/
|   |-- qba-network/             # network configuration, scripts, Caliper benchmark
|   |-- chaincode/               # exchange chaincode and Caliper callbacks
|   |-- qba/                     # circular-QBA orderer consensus plugin
|   `-- README.md
`-- README.md
```

Build outputs, `node_modules`, generated ledgers, the MSP material under `crypto-config` and the one-time
key pools are not part of the repository. The MSP material is produced by `scripts/gen.sh`, so a fresh
clone has to run it before starting the network.
The key pools are produced by the QKD links at run time and are consumed once, so they cannot be reused.

## Environment

| Component | Version |
| --- | --- |
| Go | 1.18.4 (GOPATH mode) |
| Hyperledger Fabric | 1.4.4, commit 7917a40ff6f694b34c971b1f8285de8b1ac39777 |
| Java | 1.8 |
| Spring Boot | 2.7.18 |
| Node.js | 22.16.0 with npm 10.9.2 |
| Docker / docker-compose | as shipped with Fabric 1.4 |

## Installation and demo

1. Place the plugin in the Fabric tree as `orderer/consensus/qba`, that is
   `$GOPATH/src/github.com/hyperledger/fabric/orderer/consensus/qba`, and apply
   `Blockchain Network/qba/Fabric_three_files.patch` to the three Fabric files listed in
   `Blockchain Network/qba/Fabric_baseline.txt`.
2. Put `Frontend` and `Backend` next to `qba-network`, as the scripts expect them there.
3. On a first run execute `./rebuild_new.sh` inside `qba-network` to build the binaries and the images and
   to generate the channel artifacts.
4. Start the network with `./start_network.sh` in `qba-network`.
5. Start the backend and then the frontend; see the README in each directory.
6. Load the one-time key pools onto the orderer nodes before submitting transactions. The plugin consumes
   each key triple once and refuses to reuse it.

## Throughput measurement

`qba-network/benchmarks` holds the Caliper configuration. All four workloads, buyTokenA, stake, unstake and
searchTransactions, are submitted transactions that go through endorsement, ordering, block generation,
validation and commitment; `searchTransactions` calls the chaincode function `SearchTransactions`, which
only reads, so its write set is empty.

## Notes on naming

The plugin reads the environment variables `PBFT_NODE_ID`, `PBFT_NODE_TABLE` and `PBFT_LISTEN_PORT`. The
names are kept from the PBFT plugin that this plugin replaced, and renaming them would require matching
changes in the compose files, so they are left as they are. The consensus type used in `configtx.yaml` is
`qba`.
