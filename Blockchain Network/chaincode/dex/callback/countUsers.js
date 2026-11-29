'use strict';

const G = require("./open.js");

const logger = require("@hyperledger/caliper-core").CaliperUtils.getLogger("Test");

let bc, contx;

module.exports.init = async (blockchain, context, args) => {
    bc = blockchain;
    contx = context;
};

module.exports.run = async() => {
    // Log the number of users in G.counts
    console.log("========== DEBUG: G.counts.length = " + G.counts.length + " ==========");
    for (let i = 0; i < Math.min(10, G.counts.length); i++) {
        console.log("User " + i + ": " + G.counts[i]);
    }

    let txArgs = {
        chaincodeFunction: "GetAllBalances",
        chaincodeArguments: [G.counts[0] || "user_0"]
    };

    return bc.invokeSmartContract(contx, "DEXManage", "1.0", txArgs, 10000);
};

module.exports.end = async() => {
};
