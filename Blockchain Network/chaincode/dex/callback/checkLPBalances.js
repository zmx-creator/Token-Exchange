'use strict';

const G = require("./open.js");

const logger = require("@hyperledger/caliper-core").CaliperUtils.getLogger("Test");

let bc, contx;
let index = 0;

module.exports.init = async (blockchain, context, args) => {
    bc = blockchain;
    contx = context;
    index = 0;
};

module.exports.run = async() => {
    if (index >= G.counts.length) {
        index = 0;
    }

    let user = G.counts[index];
    index++;

    // Query user's LP token balance
    let txArgs = {
        chaincodeFunction: "GetAllBalances",
        chaincodeArguments: [user]
    };

    return bc.invokeSmartContract(contx, "DEXManage", "1.0", txArgs, 10000);
};

module.exports.end = async() => {
};
