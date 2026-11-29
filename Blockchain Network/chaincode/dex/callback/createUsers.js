'use strict';

const G = require("./open.js");
const logger = require("@hyperledger/caliper-core").CaliperUtils.getLogger("Test");

let bc, contx;
let index = 0;
let totalUsers;

module.exports.init = async (blockchain, context, args) => {
    bc = blockchain;
    contx = context;
    totalUsers = G.totalUsers;
    G.initCounts(totalUsers);
};

module.exports.run = async() => {
    
    let userId = G.userPrefix + index;
    let password = "password_" + index;
    let authority = "user";
    
    let txArgs = {
        chaincodeFunction: "CreateUserAccount",
        chaincodeArguments: [userId, password, authority]
    };

    index++;
    return bc.invokeSmartContract(contx, G.contractID, G.contractVer, txArgs, 10000);
};

module.exports.end = async() => {
};

