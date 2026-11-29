'use strict';

const G = require("./open.js");

const logger = require("@hyperledger/caliper-core").CaliperUtils.getLogger("test");

let bc, contx;
let index = 0;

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
    let currentIndex = index;
    index++;

    // unstake one LP token
    let amount = "1";

    //console.log(`[UNSTAKE] Index: ${currentIndex}, User: ${user}, Amount: ${amount}`);

    let txArgs = {
        chaincodeFunction: "Unstake",
        chaincodeArguments: [user, amount]
    };

    return bc.invokeSmartContract(contx, "DEXManage", "1.0", txArgs, 10000);
};

module.exports.end = async() => {
};
