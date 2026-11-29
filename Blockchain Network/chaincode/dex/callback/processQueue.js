'use strict';

const logger = require("@hyperledger/caliper-core").CaliperUtils.getLogger("Test");

let bc, contx;

module.exports.init = async (blockchain, context, args) => {
    bc = blockchain;
    contx = context;
};

module.exports.run = async() => {
    // Call ProcessQueue to process all pending stake transactions
    // This will add users to LiquidityProvider map
    let txArgs = {
        chaincodeFunction: "ProcessQueue",
        chaincodeArguments: []
    };

    return bc.invokeSmartContract(contx, "DEXManage", "1.0", txArgs, 10000);
};

module.exports.end = async() => {
};
