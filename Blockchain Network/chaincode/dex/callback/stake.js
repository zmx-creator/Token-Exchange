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
        index = 0; // rewind the user cursor
    }

    let user = G.counts[index];
    let currentIndex = index;
    index++;

    // random stake amount of token A, 10 to 109
    // a stake of at least 10 yields about one LP token
    let amount = Math.floor(Math.random() * 100) + 10;

    //console.log(`[STAKE DEBUG] Index: ${currentIndex}, Total Users: ${G.counts.length}, User: ${user}, Amount: ${amount}`);

    let txArgs = {
        chaincodeFunction: "Stake",
        chaincodeArguments: [user, amount.toString()]
    };

    // no targetPeers, so every endorsing peer takes part
    // keeps the state of every peer consistent
    return bc.invokeSmartContract(contx, "DEXManage", "1.0", txArgs, 10000);
};

module.exports.end = async() => {
};
