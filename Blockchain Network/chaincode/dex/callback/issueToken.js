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

    // grant the initial balances to every user
    // stake: 10 to 109 token A plus the same amount of token B
    // buyTokenA: buy 1 to 10 token A, paid in token B
    // each user needs enough token B for buyTokenA and stake
    let txArgs = {
        chaincodeFunction: "UpdateUserAccount",
        chaincodeArguments: [user, "TokenA", "100000", "TokenB", "1000000", "lp token", "0"]
    };

    return bc.invokeSmartContract(contx, G.contractID, G.contractVer, txArgs, 10000);
};

module.exports.end = async() => {
};
