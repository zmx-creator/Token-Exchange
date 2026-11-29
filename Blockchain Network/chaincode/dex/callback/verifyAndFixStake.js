'use strict';

const G = require("./open.js");
const logger = require("@hyperledger/caliper-core").CaliperUtils.getLogger("Test");

let bc, contx;
let userIndex = 0;

module.exports.init = async (blockchain, context, args) => {
    bc = blockchain;
    contx = context;
    userIndex = 0;
};

module.exports.run = async() => {
    if (userIndex >= G.counts.length) {
        userIndex = 0;
    }

    let user = G.counts[userIndex];
    let currentIndex = userIndex;
    userIndex++;

// first read the LP balance of the user
    let queryArgs = {
        chaincodeFunction: "GetAllUserBalances",
        chaincodeArguments: [user]
    };

    try {
// read with a query instead of an invocation
        let queryResult = await bc.querySmartContract(contx, "DEXManage", "1.0", queryArgs, 10000);

// parse the query result
        let balanceStr = queryResult.toString();

// try to parse JSON
        let balanceData;
        try {
            balanceData = JSON.parse(balanceStr);
        } catch (e) {
// if that fails, extract the JSON fragment
            let jsonMatch = balanceStr.match(/\{.*\}/s);
            if (!jsonMatch || jsonMatch.length === 0) {
                console.log(`[VERIFY PARSE ERROR] Index: ${currentIndex}, User: ${user}, No JSON found in result: ${balanceStr.substring(0, 200)}`);

// unparsable, try a stake to repair the state
                console.log(`[FIX STAKE] Index: ${currentIndex}, User: ${user} - Parsing failed, performing stake fix`);
                let fixAmount = "50";
                let txArgs = {
                    chaincodeFunction: "Stake",
                    chaincodeArguments: [user, fixAmount]
                };
                return bc.invokeSmartContract(contx, "DEXManage", "1.0", txArgs, 10000);
            }
            balanceData = JSON.parse(jsonMatch[0]);
        }

        let lpBalance = balanceData.balances && balanceData.balances["lp token"] ? balanceData.balances["lp token"] : "0";

        console.log(`[VERIFY STAKE] Index: ${currentIndex}, User: ${user}, LP Balance: ${lpBalance}`);

// empty or zero LP balance, repair with a stake
        if (lpBalance === "" || lpBalance === "0") {
            console.log(`[FIX STAKE] Index: ${currentIndex}, User: ${user} - LP balance is empty, performing stake fix`);

// repair stake of a fixed 50
            let fixAmount = "50";

            let txArgs = {
                chaincodeFunction: "Stake",
                chaincodeArguments: [user, fixAmount]
            };

            return bc.invokeSmartContract(contx, "DEXManage", "1.0", txArgs, 10000);
        } else {
            console.log(`[VERIFY OK] Index: ${currentIndex}, User: ${user} - LP balance exists: ${lpBalance}`);

// the balance looks fine, return the query result
            return queryResult;
        }
    } catch (error) {
        console.log(`[VERIFY ERROR] Index: ${currentIndex}, User: ${user}, Error: ${error.message}`);

// the query failed, try a stake
        let fixAmount = "50";
        let txArgs = {
            chaincodeFunction: "Stake",
            chaincodeArguments: [user, fixAmount]
        };

        return bc.invokeSmartContract(contx, "DEXManage", "1.0", txArgs, 10000);
    }
};

module.exports.end = async() => {
};
