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
    index++;

    // random purchase amount between 1 and 10
    let amount = Math.floor(Math.random() * 10) + 1;

    let txArgs = {
        chaincodeFunction: "BuyTokenA",
        chaincodeArguments: [user, amount.toString()]
    };

    return bc.invokeSmartContract(contx, "DEXManage", "1.0", txArgs, 10000);
};

module.exports.end = async() => {
};
