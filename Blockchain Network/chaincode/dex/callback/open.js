'use strict';

const logger = require("@hyperledger/caliper-core").CaliperUtils.getLogger("Test");

const contractID = "DEXManage";
const contractVer = "1.0";

let bc, contx;
let counts = [];

module.exports.init = async (blockchain, context, args) => {
    bc = blockchain;
    contx = context;
};

module.exports.run = async() => {
// generate random user ids
    let userId = "user_" + Math.random().toString(36).substr(2, 9);
    counts.push(userId);

    let password = "password123";
    let authority = "user";

    let txArgs = {
        chaincodeFunction: "CreateUserAccount",
        chaincodeArguments: [userId, password, authority]
    };

    return bc.invokeSmartContract(contx, contractID, contractVer, txArgs, 10000);
};

module.exports.end = async() => {
};

module.exports.contractID = contractID;
module.exports.contractVer = contractVer;
module.exports.counts = counts;
