# Blockchain Network

Configuration, chaincode and consensus plugin of the token-exchange network.

## Contents

```
.
|-- qba-network/                 # Fabric network configuration and scripts
|   |-- base/                    # docker-compose fragments for peers, orderers, CLI
|   |-- benchmarks/              # Caliper network configuration and workload definition
|   |-- channel-artifacts/       # generated genesis block, channel transaction, anchors
|   |-- scripts/                 # environment, certificate and chaincode helper scripts
|   |-- crypto-config.yaml       # organisation and CA definitions, input to cryptogen
|   |-- configtx.yaml            # channel profile, consensus type qba, batch size and timeout
|   |-- docker-compose-cli.yaml  # end-to-end compose file
|   |-- collect_fabric_logs.sh   # collect container logs
|   |-- rebuild_new.sh           # build binaries and images, regenerate artifacts, restart
|   |-- start_network.sh         # start the network
|   |-- start_springSDK.sh       # start the backend
|   `-- start_TrackWeb.sh        # start the frontend
|-- chaincode/
|   |-- dex/
|   |   |-- DEXManage.go         # exchange chaincode
|   |   `-- callback/            # Caliper workload callbacks
|   `-- config.yaml
`-- qba/                         # circular-QBA orderer consensus plugin, see qba/doc.md
```

## Layout on the target machine

`qba` is copied into the Fabric tree at `orderer/consensus/qba`. The rest of this directory is placed
wherever the Fabric binaries are reachable; `scripts/env.sh` holds the paths, the organisation names and
the chaincode identifiers used by every other script.

## Batch settings

`scripts/gen.sh` generates the MSP material with `cryptogen` from `crypto-config.yaml`, and
`configtxgen` produces `channel-artifacts`. The generated `crypto-config` tree is not committed, so run the
scripts before starting the network.

`configtx.yaml` sets the ordering batch to at most 1000 transactions or 512 KB with a two second timeout.
A consensus instance orders whatever has reached the primary when it begins, so the number of transactions
carried by one instance depends on the offered load.
