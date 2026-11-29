'use strict';

const G = require("./open.js");

const logger = require("@hyperledger/caliper-core").CaliperUtils.getLogger("Test");

let bc, contx;
let index = 0;
let transactionTypes = ["swap", "lp", "removelp"];

module.exports.init = async (blockchain, context, args) => {
    bc = blockchain;
    contx = context;
    index = 0;
};

module.exports.run = async() => {
    if (index >= G.counts.length) {
        index = 0; // rewind the user cursor
    }

    let user = G.counts[index];
    // pick a transaction type at random
    let txType = transactionTypes[Math.floor(Math.random() * transactionTypes.length)];

    index++;

    let txArgs = {
        chaincodeFunction: "SearchTransactions",
        chaincodeArguments: [user, txType]
    };

    return bc.invokeSmartContract(contx, "DEXManage", "1.0", txArgs, 10000);
};

module.exports.end = async() => {
};
