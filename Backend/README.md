# Backend

Spring Boot service that fronts the Fabric network for the Vue front end.

## Environment

- Java 8 (mandatory), Maven wrapper included
- Spring Boot 2.7.18, Hyperledger Fabric Java SDK 1.4.4
- Node.js 22.16.0 and npm 10.9.2 are needed only by the front end

Lombok is used, so in the IDE install the Lombok plugin and enable annotation processing under
File, Settings, Build Tools, Compiler, Annotation Processors.

## Run

1. Start the Fabric network first, see `../Blockchain Network/README.md`.
2. Point `src/main/resources/application.properties` and `FabricConfig` at the peers and the channel. The
   MSP path is `src/main/resources/crypto-config`, set by `CRYPTO_CONFIG_PATH` in `FabricConfig`; that
   directory is not committed. `../qba-network/start_springSDK.sh` copies it from
   `../qba-network/crypto-config`, which `scripts/gen.sh` generates.
3. Start the service with `./mvnw spring-boot:run`, or with `../qba-network/start_springSDK.sh`.
4. The front end expects this service on its configured base URL.

## Endpoints

The controller in `src/main/java/com/example/springsdk/controller/DeFiController.java` groups the calls
into token management, liquidity pool operations, transfers and allowances, transaction history, and node
or chaincode status.

Two paths reach the ledger differently, and that difference matters when reading measurements. State
changing calls go through `invokeChaincode`, which endorses a proposal, sends it to the ordering service
and waits for commitment. Read-only history views go through `queryChaincode`, which issues
`queryByChaincode` against a peer and never enters ordering. The Caliper figures reported in the paper are
submitted-transaction figures; the `searchTransactions` workload calls the chaincode through the
submission path, not through this query path.

## Tests

`src/test/java` holds chaincode-level and integration tests. They expect a running network with the
chaincode installed and instantiated, and they create their own users.
