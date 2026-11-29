package main

import (
	"encoding/json"
    "fmt"
    "crypto/sha256"
    "encoding/hex"
    "strings"
    "time"
    "math/big"
  //  "strings"
    "strconv"

    "github.com/hyperledger/fabric/core/chaincode/shim"
    pb "github.com/hyperledger/fabric/protos/peer"
)

type DEXManageChainCode struct{
}

type Token struct {
    // basic information
    Symbol        string `json:"symbol"`        // token symbol
    Name          string `json:"name"`          // token name
    Decimals      uint8  `json:"decimals"`      // decimals
    TotalSupply   string `json:"totalSupply"`   // total supply held as a string

    // contract information
    TokenAddress  string `json:"tokenAddress"`  // token address or id
    Creator       string `json:"creator"`       // creator
    CreateTime    int64  `json:"createTime"`    // creation time

    // token type and features
    TokenType     string `json:"tokenType"`  // token type
}

type UserAccount struct {
    UserID     string            `json:"userID"`
    Password   string            `json:"password"`
    Balances   map[string]string `json:"balances"`
    Authority  string            `json:"authority"`
    Allowances map[string]map[string]string `json:"allowances"`
}

type Transaction struct{
    From string  `json:"from"`
    To string   `json:"to"`
    Amount string   `json:"amount"`
    TokenType string   `json:"token-type"`
    TransactionID string   `json:"txID"`
    Time int64  `json:"txTime"`
    TxType string  `json:"stransaction-type"`
}

type Allowance struct{
    Owner string  `json:"from"`
    Spender string   `json:"to"`
    Amount string   `json:"amount"`
    TokenType string   `json:"token-type"`
    TransactionID string   `json:"txID"`
    Time int64  `json:"txTime"`
    TxType string  `json:"transaction-type"`
}

type LiquidityPool struct {
    TokenA         string `json:"TokenA"`         // symbol of token A
    TokenB         string `json:"TokenB"`        // symbol of token B
    TokenAReserve       string `json:"TokenAReserve"`       // reserve of token A
    TokenBReserve       string `json:"TokenBReserve"`       // reserve of token B
    LpTotal    string `json:"LpTotal"`
    FeeRate       string `json:"feeRate"`        // fee rate, 0.3 percent stored as 3
    NewPrice     string   `json:"newPrice"`
    LastUpdateTime int64  `json:"lastUpdateTime"` // last update time
    Creator   string `json:"creator"`
    Address       string `json:"address"`
    MaxSlippage    string `json:"maxslippage"`
    LiquidityProvider  map[string]string
}

// SwapTransaction: one swap record
type SwapTransaction struct {
    TxID         string `json:"txId"`         // transaction id
    User         string `json:"user"`         // user id
    Type         string `json:"type"`
    TokenIn      string `json:"tokenIn"`      // input token
    TokenOut     string `json:"tokenOut"`     // output token
    AmountIn     string `json:"amountIn"`     // input amount
    AmountOut    string `json:"amountOut"`    // output amount
    FeeRate          string `json:"fee"`          // fee
    Slippage     string `json:"slippage"`     // slippage
    Price        string `json:"price"`        // execution price
    PairAddress  string `json:"pairAddress"`  // trading pair
    Time         int64  `json:"txTime"`
}

// liquidity provision record
type LiquidityProvisionRecord struct {
    RecordID        string `json:"record_id"`
    UserID          string `json:"user_id"`
    PoolAddress     string `json:"pool_address"`
    TokenAAmount string `json:"TokenA_amount"`
    TokenBAmount string `json:"TokenB_amount"`
    LPTokenAmount   string `json:"lp_token_amount"`
    Time            int64  `json:"timestamp"`
}

// liquidity removal record
type LiquidityRemovalRecord struct {
    RecordID           string `json:"record_id"`
    UserID             string `json:"user_id"`
    PoolAddress        string `json:"pool_address"`
    LPTokenAmount      string `json:"lp_token_amount"`
    TokenAReturned  string `json:"TokenA_returned"`
    TokenBReturned string `json:"TokenB_returned"`
    Time          int64  `json:"timestamp"`
}

// PendingTransaction: queued transaction, used to cut write conflicts
type PendingTransaction struct {
    TxID       string `json:"txID"`
    User       string `json:"user"`
    Type       string `json:"type"` // "buyTokenA", "stake", "unstake"
    AmountA    string `json:"amountA"`    // change in token A, positive means increase
    AmountB    string `json:"amountB"`    // change in token B
    AmountLP   string `json:"amountLP"`   // change in LP tokens
    BatchID    string `json:"batchID"`    // owning batch id
    Time       int64  `json:"timestamp"`
    Processed  bool   `json:"processed"`
}

// TransactionBatch: a batch of transactions
type TransactionBatch struct {
    BatchID       string              `json:"batchID"`
    PoolAddress   string              `json:"poolAddress"`
    PoolSnapshot  LiquidityPool       `json:"poolSnapshot"`  // pool state when the batch started
    TxCount       int                 `json:"txCount"`        // number of transactions
    Processed     bool                `json:"processed"`
    Time          int64               `json:"timestamp"`
}

//support function
func GetAddress(input string) string {
    // sha256 digest
    hash := sha256.Sum256([]byte(input))
    // hex string of 64 bits
    return hex.EncodeToString(hash[:])
}

func max(a,b int)int{
    if a>=b {
        return a
    } else{
        return b
    }
}

// CompareNum: compare two decimal strings
func CompareNum(a, b string) string {
    if a == "" {
        a = "0"
    }
    if b == "" {
        b = "0"
    }

    fa, okA := new(big.Float).SetString(a)
    fb, okB := new(big.Float).SetString(b)

    if !okA || !okB {
        return "Error"
    }

    // big.Float.Cmp returns -1, 0 or 1
    cmpResult := fa.Cmp(fb)

    switch cmpResult {
    case 1:
        return "Plus"   // a > b
    case -1:
        return "Minus"  // a < b
    case 0:
        return "Equal"  // a = b
    default:
        return "Error"
    }
}

// add
func add(a, b string) string {
    fa, okA := new(big.Float).SetString(a)
    fb, okB := new(big.Float).SetString(b)

    if !okA || !okB {
        return ""
    }

    result := new(big.Float).Add(fa, fb)
    return result.Text('f', -1)
}

// dec
func dec(a, b string) string {
    fa, okA := new(big.Float).SetString(a)
    fb, okB := new(big.Float).SetString(b)

    if !okA || !okB {
        return ""
    }

    result := new(big.Float).Sub(fa, fb)
    return result.Text('f', -1)
}

// mul
func mul(a, b string) string {
    fa, okA := new(big.Float).SetString(a)
    fb, okB := new(big.Float).SetString(b)

    if !okA || !okB {
        return ""
    }

    result := new(big.Float).Mul(fa, fb)
    return result.Text('f', -1)
}

// div with precision control and floor rounding
func div(a, b, precision string) string {
    // reject a zero divisor
    if b == "0" {
        return ""
    }

    // precision must be a non-negative integer
    prec, err := strconv.Atoi(precision)
    if err != nil || prec < 0 {
        // default precision is six decimals
        prec = 6
    }

    // parse dividend and divisor
    fa, okA := new(big.Float).SetString(a)
    fb, okB := new(big.Float).SetString(b)

    if !okA || !okB {
        return ""
    }

    // divide
    result := new(big.Float).Quo(fa, fb)

    // apply precision when flooring
    if prec >= 0 {
        // scale by ten to the power of prec
        multiplier := new(big.Float).SetInt(new(big.Int).Exp(
            big.NewInt(10),
            big.NewInt(int64(prec)),
            nil,
        ))

        // scale up and floor
        multiplied := new(big.Float).Mul(result, multiplier)

        // truncate to an integer
        intValue := new(big.Int)
        multiplied.Int(intValue)

        // scale back down
        intFloat := new(big.Float).SetInt(intValue)
        result = new(big.Float).Quo(intFloat, multiplier)
    }

    // format with the requested precision
    return result.Text('f', prec)
}

// DivWithPrecision: division with precision, floored
func DivWithPrecision(a, b string, precision int) string {
    return div(a, b, strconv.Itoa(precision))
}

// IsValidNumber: decimal format check
func IsValidNumber(s string) bool {
    if s == "" {
        return false
    }

    // parse as big.Float
    _, ok := new(big.Float).SetString(s)
    return ok
}

// MinNum: the smaller of two
func MinNum(a, b string) string {
    if !IsValidNumber(a) || !IsValidNumber(b) {
        return ""
    }

    if CompareNum(a, b) == "Minus" || CompareNum(a, b) == "Equal" {
        return a
    }
    return b
}

// MaxNum: the larger of two
func MaxNum(a, b string) string {
    if !IsValidNumber(a) || !IsValidNumber(b) {
        return ""
    }

    if CompareNum(a, b) == "Plus" || CompareNum(a, b) == "Equal" {
        return a
    }
    return b
}

// chaincode entry points
func (d *DEXManageChainCode) Init(stub shim.ChaincodeStubInterface) pb.Response {
    return shim.Success(nil)
}

func (d *DEXManageChainCode) Invoke(stub shim.ChaincodeStubInterface) pb.Response {
    fn,args := stub.GetFunctionAndParameters()
    if fn == "InitToken"{
        return d.InitToken(stub)
    } else if fn == "GetTotalSupplyByType"{
        return d.GetTotalSupplyByType(stub,args)
    } else if fn == "GetUserBalance"{
        return d.GetUserBalance(stub,args)
    } else if fn == "CreateUserAccount"{
        return d.CreateUserAccount(stub,args)
    } else if fn == "DeleteUserAccount"{
        return d.DeleteUserAccount(stub,args)
    } else if fn == "GetAllUserBalances"{
        return d.GetAllUserBalances(stub,args)
    } else if fn == "Transfer"{
        return d.Transfer(stub,args)
    } else if fn == "TransferFrom"{
        return d.TransferFrom(stub,args)
    } else if fn == "GiveAllowance"{
        return d.GiveAllowance(stub,args)
    } else if fn == "GetUserAccount"{
        return d.GetUserAccount(stub,args)
    } else if fn == "UpdateUserAccount"{
        return d.UpdateUserAccount(stub,args)
    } else if fn == "GetToken"{
        return d.GetToken(stub,args)
    } else if fn == "SearchTransferRecord"{
        return d.SearchTransferRecord(stub,args)
    } else if fn == "InitLiquidityPool"{
        return d.InitLiquidityPool(stub)
    } else if fn == "GetLiquidityPool"{
        return d.GetLiquidityPool(stub,args)
    } else if fn == "BuyTokenA"{
        return d.BuyTokenA(stub,args)
    } else if fn == "BuyTokenB"{
        return d.BuyTokenB(stub,args)
    } else if fn == "Stake"{
        return d.Stake(stub,args)
    } else if fn == "Unstake"{
        return d.Unstake(stub,args)
    } else if fn == "SearchTransactions"{
        return d.SearchTransactions(stub,args)
    } else if fn == "ProcessQueue"{
        return d.ProcessQueue(stub,args)
    } else if fn == "GetPendingStatus"{
        return d.GetPendingStatus(stub,args)
    }
    return shim.Error("Recevied unkown function invocation")
}
//

// initialise all token types
func (d *DEXManageChainCode) InitToken(stub shim.ChaincodeStubInterface) pb.Response {
    // hold one entry per token type

     txTimestamp, err := stub.GetTxTimestamp()
    if err != nil {
        return shim.Error(fmt.Sprintf("Failed to get tx timestamp: %s", err))
    }

    // use the Timestamp Seconds and Nanos fields directly
    timestamp := txTimestamp.GetSeconds()  // int64

    NewToken := make(map[string]Token)
    NewToken["TokenA"] = InitAToken("TokenA",timestamp)
    NewToken["TokenB"] = InitAToken("TokenB",timestamp)
    NewToken["lp token"] = InitAToken("lp token",timestamp)

    // write every entry to the ledger
    for tokenType, token := range NewToken {
        // marshal to JSON
        tokenJSON, err := json.Marshal(token)
        if err != nil {
            return shim.Error("序列化代币失败: " + err.Error())
        }

        // store under the token type as key
        err = stub.PutState(tokenType, tokenJSON)
        if err != nil {
            return shim.Error("保存代币到账本失败: " + err.Error())
        }
    }

    return shim.Success(nil)
}
//

// initialise one token type
func InitAToken(tokenType string,timestamp int64) Token {
    var newToken Token

    // common attributes
    newToken.Creator = "Admin"
    newToken.CreateTime = timestamp
    newToken.TokenType = tokenType
    newToken.TokenAddress = GetAddress(tokenType)

    // type specific attributes
    switch tokenType {
    case "TokenA":
        newToken.Symbol = "BTC"
        newToken.Name = "bitcoin"
        newToken.Decimals = 2
        newToken.TotalSupply = "42000000"

    case "TokenB":
        newToken.Symbol = "ETH"
        newToken.Name = "ethernum"
        newToken.Decimals = 2
        newToken.TotalSupply = "42000000"

    case "lp token":
        newToken.Symbol = "lp token"
        newToken.Name = "Liquidity Token"
        newToken.Decimals = 2
        newToken.TotalSupply = "42000000"
    }

    return newToken
}

func (d *DEXManageChainCode) GetToken(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 1 {
        return shim.Error("参数错误：需要 tokentype")
    }

    tokenType := args[0]

    // load the liquidity pool from the world state
    tokenBytes, err := stub.GetState(tokenType)
    if err != nil {
        return shim.Error("get token failed ")
    }
    if tokenBytes == nil {
        return shim.Error("token doesnt exist ")
    }

    return shim.Success(tokenBytes)
}

// total supply by token type
func (d *DEXManageChainCode) GetTotalSupplyByType(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    // convert the string to a token type
    if len(args)!=1{
        return shim.Error("invalid input")
    }
    tokenType:=args[0]

    tokenJSON, err := stub.GetState(tokenType)
    if err != nil {
        return shim.Error("读取代币数据失败: " + err.Error())
    }
    if tokenJSON == nil {
        return shim.Error("该类型的代币未初始化")
    }

    var token Token
    err = json.Unmarshal(tokenJSON, &token)
    if err != nil {
        return shim.Error("解析代币数据失败: " + err.Error())
    }

    result := map[string]string{
        "tokenAddress": token.TokenAddress,
        "symbol":       token.Symbol,
        "name":         token.Name,
        "totalSupply":  token.TotalSupply,
    }

    resultJSON, _ := json.Marshal(result)
    return shim.Success(resultJSON)
}

func (d *DEXManageChainCode) GetUserBalance(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 2 {
        return shim.Error("参数错误：需要 userId 和 token")
    }

    userID := args[0]
    token := args[1]

    // load the user account from the ledger
    accountBytes, err := stub.GetState(userID)
    if err != nil {
        return shim.Error("查询账户失败: " + err.Error())
    }
    if accountBytes == nil {
        return shim.Error("用户账户不存在: " + userID)
    }

    // unmarshal the account data
    var account UserAccount
    err = json.Unmarshal(accountBytes, &account)
    if err != nil {
        return shim.Error("反序列化账户数据失败: " + err.Error())
    }

    // read the balances
    balance := account.Balances[token]

    // return the balances
    result := map[string]string{
        "userId":  userID,
        "token":   token,
        "balance": balance,
    }

    resultBytes, _ := json.Marshal(result)
    return shim.Success(resultBytes)
}

// create an account from id and password
func (d *DEXManageChainCode) CreateUserAccount(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 3 {
        return shim.Error("参数错误：需要 userId password Authority")
    }
    userID := args[0]
    password := args[1]
    authority := args[2]

    // reject a duplicate account
    existingAccount, err := stub.GetState(userID)
    if err != nil {
        return shim.Error("查询现有账户失败: " + err.Error())
    }
    if existingAccount != nil {
        return shim.Error("用户账户已存在: " + userID)
    }

    // create the account
    newAccount := UserAccount{
        UserID:    userID,
        Password:  password,
        Balances:  make(map[string]string),
        Authority: authority,
        Allowances: make(map[string]map[string]string),
    }

    // start every balance at zero
    newAccount.Balances["TokenA"] = "0"
    newAccount.Balances["TokenB"] = "0"
    newAccount.Balances["lp token"] = "0"

    // marshal the account
    accountBytes, err := json.Marshal(newAccount)
    if err != nil {
        return shim.Error("序列化账户数据失败: " + err.Error())
    }

    // write to the ledger
    err = stub.PutState(userID, accountBytes)
    if err != nil {
        return shim.Error("保存账户到账本失败: " + err.Error())
    }

    return shim.Success([]byte("create account succeed"))
}

// delete a user account, refusing while balances remain
func (d *DEXManageChainCode) DeleteUserAccount(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 1 {
        return shim.Error("参数错误：需要 userId")
    }

    userID := args[0]

    // load the user account from the ledger
    accountBytes, err := stub.GetState(userID)
    if err != nil {
        return shim.Error("查询账户失败: " + err.Error())
    }
    if accountBytes == nil {
        return shim.Error("用户账户不存在: " + userID)
    }

    // unmarshal the account data
    var account UserAccount
    err = json.Unmarshal(accountBytes, &account)
    if err != nil {
        return shim.Error("反序列化账户数据失败: " + err.Error())
    }

    // refuse while balances remain
    hasBalance := false
    if account.Balances["lp token"]!="0"{
        hasBalance = true
        fmt.Printf("代币 lp token 还有余额: %s", account.Balances["lp token"])
    }

    if hasBalance {
        return shim.Error("账户仍有lp代币，无法销毁: " + userID)
    }

    // removing the key deletes the account
    err = stub.DelState(userID)
    if err != nil {
        return shim.Error("删除账户失败: " + err.Error())
    }
    return shim.Success([]byte("success"))
}

func (d *DEXManageChainCode) GetAllUserBalances(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 1 {
        return shim.Error("参数错误：需要 userId")
    }

    userID := args[0]

    // load the user account from the ledger
    accountBytes, err := stub.GetState(userID)
    if err != nil {
        return shim.Error("查询账户失败: " + err.Error())
    }
    if accountBytes == nil {
        return shim.Error("用户账户不存在: " + userID)
    }

    // unmarshal the account data
    var account UserAccount
    err = json.Unmarshal(accountBytes, &account)
    if err != nil {
        return shim.Error("反序列化账户数据失败: " + err.Error())
    }

    // return all balances
    result := map[string]interface{}{
        "userId":   userID,
        "balances": account.Balances,
    }

    resultBytes ,err := json.Marshal(result)
    if err != nil {
        return shim.Error("marshal error")
    }

    return shim.Success(resultBytes)
}

func (d *DEXManageChainCode) GetUserAccount(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 1 {
        return shim.Error("参数错误：需要 userID")
    }

    userID := args[0]

    // load the liquidity pool from the world state
    userBytes, err := stub.GetState(userID)
    if err != nil {
        return shim.Error("查询用户账户: " + err.Error())
    }
    if userBytes == nil {
        return shim.Error("用户账户不存在 ")
    }

    return shim.Success(userBytes)
}

func (d *DEXManageChainCode) UpdateUserAccount(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 7 {
        return shim.Error("参数错误：需要 userID,TokenAType,TokenACount,TokenBType,TokenBCount,lpTokenType,lpTokenCount")
    }

    userID:=args[0]
    TokenAType:=args[1]
    TokenACount:=args[2]
    TokenBType:=args[3]
    TokenBCount:=args[4]
    LpTokenType:=args[5]
    LpTokenCount:=args[6]

    // load the user account from the ledger
    accountBytes, err := stub.GetState(userID)
    if err != nil {
        return shim.Error("查询账户失败: " + err.Error())
    }
    if accountBytes == nil {
        return shim.Error("用户账户不存在: " + userID)
    }

    // unmarshal the account data
    var account UserAccount
    err = json.Unmarshal(accountBytes, &account)
    if err != nil {
        return shim.Error("反序列化账户数据失败: " + err.Error())
    }

    account.Balances[TokenAType]=TokenACount
    account.Balances[TokenBType]=TokenBCount
    account.Balances[LpTokenType]=LpTokenCount

    // store the updated account
    userJSON, err := json.Marshal(account)
    if err != nil {
        return shim.Error("unmarshal error")
    }
    err = stub.PutState(userID, userJSON)
    if err != nil {
        return shim.Error("unmarshal error")
    }
    return  shim.Success([]byte("update account data succeed"))
}

func (d *DEXManageChainCode) SendToken(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    // argument validation
    if len(args) != 3 {
        return shim.Error("参数数量错误，需要: to, amount, tokenSymbol")
    }

    to := args[0]
    amount := args[1]
    tokenType := args[2]

    toAccountBytes,err1:=stub.GetState(to)

    if err1 != nil {
        return shim.Error("创建授权失败:授权发出方账户读取失败")
    }

    var toAccount UserAccount
    err1 = json.Unmarshal(toAccountBytes,&toAccount)
    if err1 != nil {
        return shim.Error("创建转账失败:反序列化ownerAccount失败")
    }

    if !IsValidNumber(amount){
        return shim.Error("创建授权失败:无效输入")
    }

    toAccount.Balances[tokenType]=add(toAccount.Balances[tokenType],amount)
    newtoAccount,err1:=json.Marshal(toAccount)
    if err1 != nil {
        return shim.Error("序列化失败:toaccount")
    }

    err1 =stub.PutState(toAccount.UserID,newtoAccount)
    if err1 != nil {
        return shim.Error("更新账户数据失败")
    }
    return shim.Success([]byte("send token succeed"))
}

func (d *DEXManageChainCode) Transfer(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    // argument validation
    if len(args) != 4 {
        return shim.Error("参数数量错误，需要: from,to, amount, tokenSymbol")
    }

    from := args[0]
    to := args[1]
    amount := args[2]
    tokenType := args[3]

    if from == to {
        return shim.Error("创建转账失败:转账方和接收方不能相同")
    }

    fromAccountBytes,err1:=stub.GetState(from)
    toAccountBytes,err2:=stub.GetState(to)
    if err1 != nil {
        return shim.Error("创建转账失败:转账发出方账户读取失败")
    }
    if err2 != nil {
        return shim.Error("创建转账失败:转账接收方账户读取失败")
    }
    var fromAccount,toAccount UserAccount
    err1 = json.Unmarshal(fromAccountBytes,&fromAccount)
    err2 = json.Unmarshal(toAccountBytes,&toAccount)
    if err1 != nil {
        return shim.Error("unmarshal failed")
    }
    if err2 != nil {
        return shim.Error("unmarshal failed")
    }

    if CompareNum(fromAccount.Balances[tokenType],amount)!="Plus"{
        return shim.Error("创建转账失败:余额不足")
    }
    if !IsValidNumber(amount){
        return shim.Error("创建转账失败:无效输入")
    }

    transaction := &Transaction {
        From:from,
        To:to,
        Amount:amount,
        TokenType:tokenType,
        TransactionID:"transfer_"+stub.GetTxID(),
        Time:time.Now().Unix(),
        TxType:"transfer",
    }

    fromAccount.Balances[tokenType]=dec(fromAccount.Balances[tokenType],amount)
    toAccount.Balances[tokenType]=add(toAccount.Balances[tokenType],amount)

    newFromAccount,err1:=json.Marshal(fromAccount)
    newToAccount,err2:=json.Marshal(toAccount)
    newTransaction,err:=json.Marshal(transaction)
    if err1 != nil {
        return shim.Error("序列化失败:fromaccount")
    }
    if err2 != nil {
        return shim.Error("序列化失败:toaccount")
    }
    if err != nil {
        return shim.Error("序列化失败:transaction")
    }

    err1 =stub.PutState(fromAccount.UserID,newFromAccount)
    err2 =stub.PutState(toAccount.UserID,newToAccount)
    err =stub.PutState(transaction.TransactionID,newTransaction)
    if err1 != nil {
        return shim.Error("更新账户数据失败")
    }
    if err2 != nil {
        return shim.Error("更新账户数据失败")
    }
    if err != nil {
        return shim.Error("更新转账账户数据失败")
    }

    // read the list of transaction ids of a user
    TxIDBytes, err := stub.GetState("transferlist_"+from)
    if err != nil {
        return shim.Error("获取用户交易列表失败: " + err.Error())
    }

    var TxIDList []string
    if len(TxIDBytes) != 0 {
        err = json.Unmarshal(TxIDBytes, &TxIDList)
        if err != nil {
            return shim.Error("反序列化失败")
        }
    } else {
        TxIDList = []string{}
    }

    // append the new transaction id
    TxIDList = append(TxIDList, transaction.TransactionID)

    // store the updated id list
    newTxIDList, err := json.Marshal(TxIDList)
    if err != nil {
        return shim.Error("marshal error")
    }

    err =stub.PutState("transferlist_"+from,newTxIDList)
    if err!=nil{
        return shim.Error("save error")
    }
    return shim.Success([]byte("转账成功"))
}

func (d *DEXManageChainCode) TransferFrom(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    // argument validation
    if len(args) != 5 {
        return shim.Error("参数数量错误，需要: spender, from, to, amount, tokenSymbol")
    }

    spender := args[0]
    from := args[1]
    to := args[2]
    amount := args[3]
    tokenType := args[4]

    // input validation
    if spender == "" || from == "" || to == "" || amount == "" || tokenType == "" {
        return shim.Error("参数不能为空")
    }

    if from == to {
        return shim.Error("创建授权转账失败: 转账方和接收方不能相同")
    }
    if from == spender {
        return shim.Error("创建授权转账失败: 不能给自己授权转账")
    }

    // load the account
    fromAccountBytes, err := stub.GetState(from)
    if err != nil {
        return shim.Error(fmt.Sprintf("获取转账方账户失败: %s", err.Error()))
    }
    if fromAccountBytes == nil {
        return shim.Error("转账方账户不存在: " + from)
    }

    toAccountBytes, err := stub.GetState(to)
    if err != nil {
        return shim.Error(fmt.Sprintf("获取接收方账户失败: %s", err.Error()))
    }
    if toAccountBytes == nil {
        return shim.Error("接收方账户不存在: " + to)
    }

    // unmarshal the account
    var fromAccount UserAccount
    var toAccount UserAccount

    if err := json.Unmarshal(fromAccountBytes, &fromAccount); err != nil {
        return shim.Error(fmt.Sprintf("反序列化转账方账户失败: %s", err.Error()))
    }

    if err := json.Unmarshal(toAccountBytes, &toAccount); err != nil {
        return shim.Error(fmt.Sprintf("反序列化接收方账户失败: %s", err.Error()))
    }

    // check the sender balance
    fromBalance, exists := fromAccount.Balances[tokenType]
    if !exists {
        fromBalance = "0"
    }

    if CompareNum(fromBalance, amount) != "Plus" {
        return shim.Error("创建授权转账失败: 账户余额不足")
    }

    // check the allowance
    if fromAccount.Allowances == nil {
        return shim.Error("创建授权转账失败: 没有授权记录")
    }

    spenderAllowance, exists := fromAccount.Allowances[spender]
    if !exists || spenderAllowance == nil {
        return shim.Error("创建授权转账失败: 没有对该用户的授权")
    }

    allowanceAmount, exists := spenderAllowance[tokenType]
    if !exists || allowanceAmount == "" {
        allowanceAmount = "0"
    }

    if CompareNum(allowanceAmount, amount) != "Plus" {
        return shim.Error(fmt.Sprintf("创建授权转账失败: 授权余额不足。可用: %s, 需要: %s", allowanceAmount, amount))
    }

    // check the amount
    if !IsValidNumber(amount) {
        return shim.Error("创建授权转账失败: 无效输入")
    }

    // record the transaction
    transaction := &Transaction{
        From:          from,
        To:            to,
        Amount:        amount,
        TokenType:     tokenType,
        TransactionID: "transferFrom_"+stub.GetTxID(),
        Time:          time.Now().Unix(),
        TxType:        "transferFrom",
    }

    // update the balances
    var err1, err2, err3 error

    // debit the sender
    fromAccount.Balances[tokenType]= dec(fromAccount.Balances[tokenType], amount)

    toCurrentBalance, exists := toAccount.Balances[tokenType]
    if !exists {
        toCurrentBalance = "0"
    }
    toAccount.Balances[tokenType]= add(toCurrentBalance, amount)

    fromAccount.Allowances[spender][tokenType]= dec(allowanceAmount, amount)

    newFromAccount, err1 := json.Marshal(fromAccount)
    newToAccount, err2 := json.Marshal(toAccount)
    newTransaction, err3 := json.Marshal(transaction)

    if err1 != nil {
        return shim.Error("序列化失败: fromAccount")
    }
    if err2 != nil {
        return shim.Error("序列化失败: toAccount")
    }
    if err3 != nil {
        return shim.Error("序列化失败: transaction")
    }

    err1 = stub.PutState(fromAccount.UserID, newFromAccount)
    err2 = stub.PutState(toAccount.UserID, newToAccount)
    err3 = stub.PutState(transaction.TransactionID, newTransaction)

    if err1 != nil {
        return shim.Error("更新转账方账户数据失败")
    }
    if err2 != nil {
        return shim.Error("更新接收方账户数据失败")
    }
    if err3 != nil {
        return shim.Error("保存交易记录失败")
    }

    // read the list of transaction ids of a user
    TxIDBytes, err := stub.GetState("transferlist_"+from)
    if err != nil {
        return shim.Error("获取用户交易列表失败: " + err.Error())
    }

    var TxIDList []string
    if len(TxIDBytes) != 0 {
        err = json.Unmarshal(TxIDBytes, &TxIDList)
        if err != nil {
            return shim.Error("反序列化失败")
        }
    } else {
        TxIDList = []string{}
    }

    // append the new transaction id
    TxIDList = append(TxIDList, transaction.TransactionID)

    // store the updated id list
    newTxIDList, err := json.Marshal(TxIDList)
    if err != nil {
        return shim.Error("marshal error")
    }

    err =stub.PutState("transferlist_"+from,newTxIDList)
    if err!=nil{
        return shim.Error("save error")
    }

    return shim.Success([]byte("授权转账成功"))
}

func (d *DEXManageChainCode) GiveAllowance(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    // argument validation
    if len(args) != 4 {
        return shim.Error("参数数量错误，需要: from,to, amount, tokenSymbol")
    }

    owner := args[0]
    spender := args[1]
    amount := args[2]
    tokenType := args[3]

    if owner == spender {
        return shim.Error("创建授权失败:不能给自己授权")
    }

    ownerAccountBytes,err1:=stub.GetState(owner)
    spenderAccountBytes,err2:=stub.GetState(spender)

    if err1 != nil {
        return shim.Error("创建授权失败:授权发出方账户读取失败")
    }
    if err2 != nil {
        return shim.Error("创建授权失败:授权接收方账户读取失败")
    }

    var ownerAccount UserAccount
    var spenderAccount UserAccount
    err1 = json.Unmarshal(ownerAccountBytes,&ownerAccount)
    err2 = json.Unmarshal(spenderAccountBytes,&spenderAccount)
    if err1 != nil {
        return shim.Error("创建转账失败:反序列化ownerAccount失败")
    }
    if err2 != nil {
        return shim.Error("创建转账失败:反序列化spenderAccount失败")
    }

    if CompareNum(ownerAccount.Balances[tokenType],amount)!="Plus"{
        return shim.Error("创建授权失败:余额不足")
    }
    if !IsValidNumber(amount){
        return shim.Error("创建授权失败:无效输入")
    }

    if ownerAccount.Allowances == nil {
        ownerAccount.Allowances = make(map[string]map[string]string)
    }
    if ownerAccount.Allowances[spender] == nil {
        ownerAccount.Allowances[spender] = make(map[string]string)
    }

    currentAllowance := ownerAccount.Allowances[spender][tokenType]
    if currentAllowance == "" {
        currentAllowance="0"
    }
    newAllowance := add(currentAllowance, amount)

    allowance:=&Allowance{
        Owner:owner,
        Spender:spender,
        Amount:amount,
        TokenType:tokenType,
        TransactionID:"allowance_"+stub.GetTxID(),
        Time:time.Now().Unix(),
        TxType:"allowance",
    }

    ownerAccount.Allowances[spender][tokenType] = newAllowance

    newOwnerAccount,err1:=json.Marshal(ownerAccount)
    newAllowanceBytes,err:=json.Marshal(allowance)
    if err1 != nil {
        return shim.Error("序列化失败:fromaccount")
    }
    if err != nil {
        return shim.Error("序列化失败:allowance")
    }

    err1 =stub.PutState(ownerAccount.UserID,newOwnerAccount)
    err =stub.PutState(allowance.TransactionID,newAllowanceBytes)
    if err1 != nil {
        return shim.Error("更新账户数据失败")
    }
    if err != nil {
        return shim.Error("更新转账账户数据失败")
    }

    // read the list of transaction ids of a user
    TxIDBytes, err := stub.GetState("transferlist_"+owner)
    if err != nil {
        return shim.Error("获取用户交易列表失败: " + err.Error())
    }

    var TxIDList []string
    if len(TxIDBytes) != 0 {
        err = json.Unmarshal(TxIDBytes, &TxIDList)
        if err != nil {
            return shim.Error("反序列化失败")
        }
    } else {
        TxIDList = []string{}
    }

    // append the new transaction id
    TxIDList = append(TxIDList, allowance.TransactionID)

    // store the updated id list
    newTxIDList, err := json.Marshal(TxIDList)
    if err != nil {
        return shim.Error("marshal error")
    }

    err =stub.PutState("transferlist_"+owner,newTxIDList)
    if err!=nil{
        return shim.Error("save error")
    }

    return shim.Success([]byte("授权成功"))
}

// Search For History
func (d *DEXManageChainCode) SearchTransferRecord(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    // arguments: user, transactionType
    if len(args) != 2 {
        return shim.Error("参数数量错误，需要: user,type")
    }

    user := args[0]
    txType:=args[1]
    // read the list of transaction ids of a user
    txListBytes, err := stub.GetState("transferlist_"+user)
    if err != nil {
        return shim.Error("获取交易列表失败: " + err.Error())
    }
    if txListBytes == nil {
        return shim.Success([]byte("[]")) // return an empty array
    }

    var txIDs []string
    err = json.Unmarshal(txListBytes, &txIDs)
    if err != nil {
        return shim.Error("反序列化交易列表失败: " + err.Error())
    }

    var results_transfer []Transaction
    var results_allowance []Allowance
    for _, txID := range txIDs {
        if !strings.HasPrefix(txID, txType+"_") {
            continue
        }

        txBytes, err := stub.GetState(txID)
        if err != nil {
            continue
        }

        if txType=="transfer"||txType=="transferFrom"{
            var temp Transaction
            err = json.Unmarshal(txBytes, &temp)
            if err != nil {
                continue
            }

            results_transfer = append(results_transfer, temp)
        }
        if txType=="allowance"{
            var temp Allowance
            err = json.Unmarshal(txBytes, &temp)
            if err != nil {
                continue
            }

            results_allowance = append(results_allowance, temp)
        }
    }
    if txType=="transfer"||txType=="transferFrom"{
        resultsJSON, err := json.Marshal(results_transfer)
        if err != nil {
            return shim.Error("序列化结果失败: " + err.Error())
        }
        return shim.Success(resultsJSON)
    }
    if txType=="allowance"{
        resultsJSON, err := json.Marshal(results_allowance)
        if err != nil {
            return shim.Success(resultsJSON)
        }
    }
    return shim.Success([]byte("[]"))
}

// initialise the liquidity pool
func (d *DEXManageChainCode)InitLiquidityPool(stub shim.ChaincodeStubInterface) pb.Response {

    txTimestamp, err := stub.GetTxTimestamp()
    if err != nil {
        return shim.Error(fmt.Sprintf("Failed to get tx timestamp: %s", err))
    }

    // use the Timestamp Seconds and Nanos fields directly
    timestamp := txTimestamp.GetSeconds()  // int64

    liquidityPool :=&LiquidityPool{
        TokenA:"BTC",
        TokenB:"TOK",
        TokenAReserve:"12600000",
        TokenBReserve:"12600000",
        LpTotal:"12600000",
        FeeRate:"0.0003",
        Creator:GetAddress("Admin"),
        Address:GetAddress(GetAddress("Admin")),
        LastUpdateTime:timestamp,
        MaxSlippage:"0.01",
        LiquidityProvider:make(map[string]string),
    }
    liquidityPool.LiquidityProvider["Admin"]="12600000"
    liquidityPool.NewPrice=div(liquidityPool.TokenBReserve,liquidityPool.TokenAReserve,"10")
    poolBytes ,err := json.Marshal(liquidityPool)
    if err!= nil {
        return shim.Error("marshal error")
    }

    err = stub.PutState(liquidityPool.Address, poolBytes)
    if err != nil {
        return shim.Error("save error")
    }

    return shim.Success(nil)
}

func (d *DEXManageChainCode) GetLiquidityPool(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 1 {
        return shim.Error("参数错误：需要 liquidityPoolAddress")
    }

    poolAddress := args[0]

    // load the liquidity pool from the world state
    poolBytes, err := stub.GetState(GetAddress(GetAddress(poolAddress)))
    if err != nil {
        return shim.Error("查询流动性池失败: " + err.Error())
    }
    if poolBytes == nil {
        return shim.Error("流动性池不存在: " + poolAddress)
    }

    return shim.Success(poolBytes)
}
func (d *DEXManageChainCode) UpdateLiquidityPool(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 3 {
        return shim.Error("参数错误：需要 liquidityPoolAddress TokenAAmount  TokenBAmount ")
    }

    poolAddress := args[0]
    TokenAAmount:=args[1]
    TokenBAmount:=args[2]

    // load the liquidity pool from the world state
    poolBytes, err := stub.GetState(GetAddress(GetAddress(poolAddress)))

    if err != nil {
        return shim.Error("查询流动性池失败: " + err.Error())
    }
    if poolBytes == nil {
        return shim.Error("流动性池不存在: " + poolAddress)
    }

    var pool LiquidityPool
    err = json.Unmarshal(poolBytes,&pool)
    if err!=nil {
        return shim.Error("反序列化失败: " + err.Error())
    }

    pool.TokenAReserve=TokenAAmount
    pool.TokenBReserve=TokenBAmount
    pool.NewPrice=div(pool.TokenBReserve,pool.TokenAReserve,"5")

    newPool,err:=json.Marshal(pool)
    if err!=nil{
        return shim.Error("序列化失败: " + err.Error())
    }

    err =stub.PutState(pool.Address,newPool)
    if err!=nil{
        return shim.Error("序列化失败: " + err.Error())
    }

    return shim.Success([]byte("success"))
}

// BuyTokenA: queued buy, which cuts write conflicts
func (d *DEXManageChainCode) BuyTokenA(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 2 {
        return shim.Error("参数数量错误，需要: user, TokenAAmount")
    }

    user := args[0]
    tokenAAmount := args[1]

    // read the pool state
    poolBytes, err := stub.GetState(GetAddress(GetAddress("Admin")))
    if err != nil {
        return shim.Error("获取流动池失败: " + err.Error())
    }

    var pool LiquidityPool
    err = json.Unmarshal(poolBytes,&pool)
    if err!=nil{
        return shim.Error("反序列化失败")
    }

    // validate the arguments
    if !IsValidNumber(tokenAAmount){
        return shim.Error("金额参数无效")
    }

    // constant product calculation
    k := mul(pool.TokenAReserve, pool.TokenBReserve)

    // amount of token B required
    newTokenAReserve := dec(pool.TokenAReserve, tokenAAmount)
    newTokenBReserve := div(k, newTokenAReserve, "10")
    tokenBRequired := dec(newTokenBReserve, pool.TokenBReserve)
    tokenBRequiredWithFee := mul(tokenBRequired, add("1", pool.FeeRate))

    // slippage
    expectedPrice := div(tokenBRequired, tokenAAmount, "10")
    currentPrice := div(pool.TokenBReserve, pool.TokenAReserve, "10")
    slippage := div(dec(expectedPrice, currentPrice), currentPrice, "10")

    if strings.HasPrefix(slippage, "-") {
        slippage = strings.TrimPrefix(slippage, "-")
    }

    if CompareNum(slippage, pool.MaxSlippage) == "Plus" {
        return shim.Error("error: slippage is out of max slippage")
    }

    userBytes, err := stub.GetState(user)
    if err != nil {
        return shim.Error("获取user失败: " + err.Error())
    }

    var usr UserAccount
    err = json.Unmarshal(userBytes,&usr)
    if err != nil {
        return shim.Error("反序列化user失败")
    }

    // check the user balance
    if CompareNum(usr.Balances["TokenB"], tokenBRequiredWithFee) == "Minus" {
        return shim.Error("TokenB余额不足")
    }

    // update the user balance immediately
    usr.Balances["TokenA"] = add(usr.Balances["TokenA"], tokenAAmount)
    usr.Balances["TokenB"] = dec(usr.Balances["TokenB"], tokenBRequiredWithFee)

    newUser,err:=json.Marshal(usr)
    if err != nil {
        return shim.Error("序列化user失败")
    }
    err = stub.PutState(user, newUser)
    if err != nil {
        return shim.Error("保存user状态失败: " + err.Error())
    }

    txTimestamp, err123 := stub.GetTxTimestamp()
    if err123 != nil {
        return shim.Error(fmt.Sprintf("Failed to get tx timestamp: %s", err123))
    }
    timestamp := txTimestamp.GetSeconds()

    txID := "swap_" + stub.GetTxID()
    pendingTx := PendingTransaction{
        TxID:     txID,
        User:     user,
        Type:     "buyTokenA",
        AmountA:  tokenAAmount,
        AmountB:  tokenBRequiredWithFee,
        AmountLP: "0",
        BatchID:  "",
        Time:     timestamp,
        Processed: false,
    }

    pendingTxBytes, err := json.Marshal(pendingTx)
    if err != nil {
        return shim.Error("序列化待处理交易失败")
    }

    pendingKey := "pending_tx_" + txID
    err = stub.PutState(pendingKey, pendingTxBytes)
    if err != nil {
        return shim.Error("保存待处理交易失败")
    }

    TxIDBytes, err := stub.GetState("txid_"+user)
    if err != nil {
        return shim.Error("获取用户交易列表失败: " + err.Error())
    }

    var TxIDList []string
    if len(TxIDBytes) != 0 {
        err = json.Unmarshal(TxIDBytes, &TxIDList)
        if err != nil {
            return shim.Error("反序列化失败")
        }
    } else {
        TxIDList = []string{}
    }

    TxIDList = append(TxIDList, txID)
    newTxIDList, err := json.Marshal(TxIDList)
    if err != nil {
        return shim.Error("marshal error")
    }

    err =stub.PutState("txid_"+user,newTxIDList)
    if err!=nil{
        return shim.Error("save error")
    }

    return shim.Success([]byte("succeed buy token - queued"))
}

// BuyTokenB: buy the base token
func (d *DEXManageChainCode) BuyTokenB(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 2 {
        return shim.Error("参数数量错误，需要: user, TokenBAmount")
    }

    user := args[0]
    tokenBAmount := args[1]

     // read the pool state
    poolBytes, err := stub.GetState(GetAddress(GetAddress("Admin")))
    if err != nil {
        return shim.Error("获取流动池失败: " + err.Error())
    }

    var pool LiquidityPool
    err = json.Unmarshal(poolBytes, &pool)
    if err != nil {
        return shim.Error("反序列化失败")
    }

    // validate the arguments
    if !IsValidNumber(tokenBAmount) {
        return shim.Error("TokenB数量参数无效")
    }

    // constant product calculation
    k := mul(pool.TokenAReserve, pool.TokenBReserve)

    newTokenBReserve := dec(pool.TokenBReserve, tokenBAmount)

    // reserve of token A after the trade
    newTokenAReserve := div(k, newTokenBReserve, "10")

    tokenARequired := dec(newTokenAReserve, pool.TokenAReserve)

    tokenARequiredWithFee := mul(tokenARequired, add("1", pool.FeeRate))

    // slippage
    expectedPrice := div(tokenARequired, tokenBAmount, "10")
    currentPrice := div(pool.TokenAReserve, pool.TokenBReserve, "10")
    slippage := div(dec(expectedPrice, currentPrice), currentPrice, "10")

    if strings.HasPrefix(slippage, "-") {
        slippage = strings.TrimPrefix(slippage, "-")
    }

    if CompareNum(slippage, pool.MaxSlippage) == "Plus" {
        return shim.Error("error: slippage is out of max slippage")
    }

    userBytes, err := stub.GetState(user)
    if err != nil {
        return shim.Error("获取user失败: " + err.Error())
    }

    var usr UserAccount
    err = json.Unmarshal(userBytes,&usr)
    if err != nil {
        return shim.Error("反序列化user失败")
    }

    if CompareNum(usr.Balances["TokenA"], tokenARequiredWithFee) == "Minus" {
        return shim.Error("TokenA余额不足")
    }

    usr.Balances["TokenB"] = add(usr.Balances["TokenB"], tokenBAmount)
    usr.Balances["TokenA"] = dec(usr.Balances["TokenA"], tokenARequiredWithFee)

    pool.TokenBReserve = newTokenBReserve
    pool.TokenAReserve = newTokenAReserve

    newUser,err:=json.Marshal(usr)
    if err != nil {
        return shim.Error("序列化user失败")
    }
    err = stub.PutState(user, newUser)
    if err != nil {
        return shim.Error("保存池子状态失败: " + err.Error())
    }

    txTimestamp, err123 := stub.GetTxTimestamp()
    if err123 != nil {
        return shim.Error(fmt.Sprintf("Failed to get tx timestamp: %s", err123))
    }

    // use the Timestamp Seconds and Nanos fields directly
    timestamp := txTimestamp.GetSeconds()  // int64
    // update the pool state
    pool.LastUpdateTime = timestamp
    pool.NewPrice = div(pool.TokenBReserve, pool.TokenAReserve, "10")

    newPool, err := json.Marshal(pool)
    if err != nil {
        return shim.Error("序列化池子失败")
    }

    err = stub.PutState(pool.Address, newPool)
    if err != nil {
        return shim.Error("保存池子状态失败: " + err.Error())
    }

    tx := SwapTransaction{
        TxID:        "swap_" + stub.GetTxID(),
        User:        user,
        Type:        "buyTokenB",
        TokenIn:     "TokenA",
        TokenOut:    "TokenB",
        AmountIn:    tokenARequiredWithFee,
        AmountOut:   tokenBAmount,
        FeeRate:         pool.FeeRate,
        Price:       div(tokenARequiredWithFee, tokenBAmount, "10"),
        Time:        timestamp,
        Slippage:    slippage,
        PairAddress: "TokenA -> TokenB",
    }

    // read the list of transaction ids of a user
    TxIDBytes, err := stub.GetState("txid_"+user)
    if err != nil {
        return shim.Error("获取用户交易列表失败: " + err.Error())
    }

    var TxIDList []string
    if len(TxIDBytes) != 0 {
        err = json.Unmarshal(TxIDBytes, &TxIDList)
        if err != nil {
            return shim.Error("反序列化失败")
        }
    } else {
        TxIDList = []string{}
    }

    // append the new transaction id
    TxIDList = append(TxIDList, tx.TxID)

    // store the updated id list
    newTxIDList, err := json.Marshal(TxIDList)
    if err != nil {
        return shim.Error("marshal error")
    }

    newTx,err:=json.Marshal(tx)
    if err!=nil{
        return shim.Error("marshal error")
    }

    err =stub.PutState(tx.TxID,newTx)
    if err!=nil{
        return shim.Error("save error")
    }

    err =stub.PutState("txid_"+user,newTxIDList)
    if err!=nil{
        return shim.Error("save error")
    }

    return shim.Success([]byte("succeed buy token"))
}

// Stake: queued provision, which cuts write conflicts
func (d *DEXManageChainCode) Stake(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 2 {
        return shim.Error("参数数量错误，需要: user, TokenAAmount")
    }

    user := args[0]
    tokenAAmount := args[1]

    // read the pool state
    poolBytes, err := stub.GetState(GetAddress(GetAddress("Admin")))
    if err != nil {
        return shim.Error("获取流动池失败: " + err.Error())
    }

    var pool LiquidityPool
    err = json.Unmarshal(poolBytes,&pool)
    if err!=nil{
        return shim.Error("反序列化失败")
    }

    // validate the arguments
    if !IsValidNumber(tokenAAmount){
        return shim.Error("金额参数无效")
    }

    // amount of token B required
    priceRatio := div(pool.TokenBReserve, pool.TokenAReserve, "10")
    requiredTokenBAmount := mul(tokenAAmount, priceRatio)

    shareRatio := div(tokenAAmount, pool.TokenAReserve, "10")
    lpAmount := mul(pool.LpTotal, shareRatio)

    userBytes, err := stub.GetState(user)
    if err != nil {
        return shim.Error("获取user失败: " + err.Error())
    }

    var usr UserAccount
    err = json.Unmarshal(userBytes, &usr)
    if err != nil {
        return shim.Error("反序列化用户账户失败: " + err.Error())
    }

    // check the user balance
    if CompareNum(usr.Balances["TokenA"], tokenAAmount) == "Minus" {
        return shim.Error("TokenA余额不足")
    }

    if CompareNum(usr.Balances["TokenB"], requiredTokenBAmount) == "Minus" {
        return shim.Error("TokenB余额不足")
    }

    // update the user balance immediately
    usr.Balances["TokenA"] = dec(usr.Balances["TokenA"], tokenAAmount)
    usr.Balances["TokenB"] = dec(usr.Balances["TokenB"], requiredTokenBAmount)

    currentLP := usr.Balances["lp token"]
    if currentLP == "" || currentLP == "0" {
        usr.Balances["lp token"] = lpAmount
    } else {
        usr.Balances["lp token"] = add(currentLP, lpAmount)
    }

    newUser,err:=json.Marshal(usr)
    if err != nil {
        return shim.Error("序列化user失败")
    }

    err = stub.PutState(user, newUser)
    if err != nil {
        return shim.Error("保存user状态失败: " + err.Error())
    }

    err = stub.PutState(user, newUser)
    if err != nil {
    }

    txTimestamp, err123 := stub.GetTxTimestamp()
    if err123 != nil {
        return shim.Error(fmt.Sprintf("Failed to get tx timestamp: %s", err123))
    }
    timestamp := txTimestamp.GetSeconds()

    // queue the transaction instead of touching the pool
    txID := "lp_" + stub.GetTxID()
    pendingTx := PendingTransaction{
        TxID:     txID,
        User:     user,
        Type:     "stake",
        AmountA:  tokenAAmount,
        AmountB:  requiredTokenBAmount,
        AmountLP: lpAmount,
        BatchID:  "",
        Time:     timestamp,
        Processed: false,
    }

    pendingTxBytes, err := json.Marshal(pendingTx)
    if err != nil {
        return shim.Error("序列化待处理交易失败")
    }

    pendingKey := "pending_tx_" + txID
    err = stub.PutState(pendingKey, pendingTxBytes)
    if err != nil {
        return shim.Error("保存待处理交易失败")
    }

    // record the transaction id
    TxIDBytes, err := stub.GetState("txid_"+user)
    if err != nil {
        return shim.Error("获取用户交易列表失败: " + err.Error())
    }

    var TxIDList []string
    if len(TxIDBytes) != 0 {
        err = json.Unmarshal(TxIDBytes, &TxIDList)
        if err != nil {
            return shim.Error("反序列化交易列表失败")
        }
    } else {
        TxIDList = []string{}
    }

    TxIDList = append(TxIDList, txID)
    newTxIDList, err := json.Marshal(TxIDList)
    if err != nil {
        return shim.Error("序列化交易列表失败")
    }

    err = stub.PutState("txid_"+user, newTxIDList)
    if err != nil {
        return shim.Error("保存用户交易列表失败")
    }

    result := fmt.Sprintf("成功提供流动性: %s TokenA + %s TokenB = %s LPToken - queued",
        tokenAAmount, requiredTokenBAmount, lpAmount)
    return shim.Success([]byte(result))
}

// Unstake: queued removal of liquidity
func (d *DEXManageChainCode) Unstake(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    if len(args) != 2 {
        return shim.Error("参数数量错误，需要: user, LPTokenAmount")
    }

    user := args[0]
    lpTokenAmount := args[1]

    // read the pool state
    poolBytes, err := stub.GetState(GetAddress(GetAddress("Admin")))
    if err != nil {
        return shim.Error("获取流动池失败: " + err.Error())
    }

    var pool LiquidityPool
    err = json.Unmarshal(poolBytes, &pool)
    if err != nil {
        return shim.Error("反序列化失败: " + err.Error())
    }

    // validate the arguments
    if !IsValidNumber(lpTokenAmount) {
        return shim.Error("LP代币数量参数无效")
    }

    userBytes, err := stub.GetState(user)
    if err != nil {
        return shim.Error("获取user失败: " + err.Error())
    }

    var usr UserAccount
    err = json.Unmarshal(userBytes, &usr)
    if err != nil {
        return shim.Error("反序列化用户账户失败: " + err.Error())
    }

    userLPTokens := usr.Balances["lp token"]
    if userLPTokens == "" {
        userLPTokens = "0"
    }

    if CompareNum(userLPTokens, lpTokenAmount) == "Minus" {
        return shim.Error("LP代币余额不足")
    }

    share := div(lpTokenAmount, pool.LpTotal, "10")
    tokenAReturn := mul(pool.TokenAReserve, share)
    tokenBReturn := mul(pool.TokenBReserve, share)

    // update the user balance immediately
    usr.Balances["TokenA"] = add(usr.Balances["TokenA"], tokenAReturn)
    usr.Balances["TokenB"] = add(usr.Balances["TokenB"], tokenBReturn)
    usr.Balances["lp token"] = dec(usr.Balances["lp token"], lpTokenAmount)

    newUser,err:=json.Marshal(usr)
    if err != nil {
        return shim.Error("序列化user失败")
    }
    err = stub.PutState(user, newUser)
    if err != nil {
        return shim.Error("保存user状态失败: " + err.Error())
    }

    txTimestamp, err123 := stub.GetTxTimestamp()
    if err123 != nil {
        return shim.Error(fmt.Sprintf("Failed to get tx timestamp: %s", err123))
    }
    timestamp := txTimestamp.GetSeconds()

    // queue the transaction instead of touching the pool
    txID := "removelp_" + stub.GetTxID()
    pendingTx := PendingTransaction{
        TxID:     txID,
        User:     user,
        Type:     "unstake",
        AmountA:  tokenAReturn,
        AmountB:  tokenBReturn,
        AmountLP: lpTokenAmount,
        BatchID:  "",
        Time:     timestamp,
        Processed: false,
    }

    pendingTxBytes, err := json.Marshal(pendingTx)
    if err != nil {
        return shim.Error("序列化待处理交易失败")
    }

    pendingKey := "pending_tx_" + txID
    err = stub.PutState(pendingKey, pendingTxBytes)
    if err != nil {
        return shim.Error("保存待处理交易失败")
    }

    // record the transaction id
    TxIDBytes, err := stub.GetState("txid_"+user)
    if err != nil {
        return shim.Error("获取用户交易列表失败: " + err.Error())
    }

    var TxIDList []string
    if len(TxIDBytes) != 0 {
        err = json.Unmarshal(TxIDBytes, &TxIDList)
        if err != nil {
            return shim.Error("反序列化交易列表失败")
        }
    } else {
        TxIDList = []string{}
    }

    TxIDList = append(TxIDList, txID)
    newTxIDList, err := json.Marshal(TxIDList)
    if err != nil {
        return shim.Error("序列化交易列表失败")
    }

    err = stub.PutState("txid_"+user, newTxIDList)
    if err != nil {
        return shim.Error("保存用户交易列表失败")
    }

    result := fmt.Sprintf("成功取回流动性: %s LPToken -> %s TokenA + %s TokenB - queued",
        lpTokenAmount, tokenAReturn, tokenBReturn)
    return shim.Success([]byte(result))
}

// Search For History
func (d *DEXManageChainCode) SearchTransactions(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    // arguments: user, transactionType
    if len(args) != 2 {
        return shim.Error("参数数量错误，需要: user,type")
    }

    user := args[0]
    txType:=args[1]
    // read the list of transaction ids of a user
    txListBytes, err := stub.GetState("txid_"+user)
    if err != nil {
        return shim.Error("获取交易列表失败: " + err.Error())
    }
    if txListBytes == nil {
        return shim.Success([]byte("[]")) // return an empty array
    }

    var txIDs []string
    err = json.Unmarshal(txListBytes, &txIDs)
    if err != nil {
        return shim.Error("反序列化交易列表失败: " + err.Error())
    }

    var results_swap []SwapTransaction
    var results_lp []LiquidityProvisionRecord
    var results_removelp []LiquidityRemovalRecord
    for _, txID := range txIDs {
        if !strings.HasPrefix(txID, txType+"_") {
            continue
        }

        txBytes, err := stub.GetState(txID)
        if err != nil {
            continue
        }

        if txType=="swap"{
            var temp SwapTransaction
            err = json.Unmarshal(txBytes, &temp)
            if err != nil {
                continue
            }

            results_swap = append(results_swap, temp)
        }
        if txType=="lp"{
            var temp LiquidityProvisionRecord
            err = json.Unmarshal(txBytes, &temp)
            if err != nil {
                continue
            }

            results_lp = append(results_lp, temp)
        }
        if txType=="removelp"{
            var temp LiquidityRemovalRecord
            err = json.Unmarshal(txBytes, &temp)
            if err != nil {
                continue
            }

            results_removelp = append(results_removelp, temp)
        }
    }
    if txType=="swap"{
        resultsJSON, err := json.Marshal(results_swap)
        if err != nil {
            return shim.Error("序列化结果失败: " + err.Error())
        }
        return shim.Success(resultsJSON)
    }
    if txType=="lp"{
        resultsJSON, err := json.Marshal(results_lp)
        if err != nil {
            return shim.Success(resultsJSON)
        }
    }
    if txType=="removelp"{
        resultsJSON, err := json.Marshal(results_removelp)
        if err != nil {
            return shim.Success(resultsJSON)
        }
    }

    return shim.Success([]byte("[]"))
}

// ProcessQueue: apply queued transactions and update the pool
// ProcessQueue should be called periodically to settle the pool
func (d *DEXManageChainCode) ProcessQueue(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    // read the pool state
    poolAddress := GetAddress(GetAddress("Admin"))
    poolBytes, err := stub.GetState(poolAddress)
    if err != nil {
        return shim.Error("获取流动池失败: " + err.Error())
    }

    var pool LiquidityPool
    err = json.Unmarshal(poolBytes, &pool)
    if err != nil {
        return shim.Error("反序列化池失败: " + err.Error())
    }

    // read all queued transactions
    iterator, err := stub.GetStateByRange("pending_tx_", "pending_tx_~")
    if err != nil {
        return shim.Error("获取待处理交易失败: " + err.Error())
    }
    defer iterator.Close()

    processedCount := 0
    var processedTxIDs []string

    for iterator.HasNext() {
        queryResponse, err := iterator.Next()
        if err != nil {
            return shim.Error("迭代器错误: " + err.Error())
        }

        var pendingTx PendingTransaction
        err = json.Unmarshal(queryResponse.Value, &pendingTx)
        if err != nil {
            continue
        }

        if pendingTx.Processed {
            continue
        }

        switch pendingTx.Type {
        case "buyTokenA":
            pool.TokenAReserve = dec(pool.TokenAReserve, pendingTx.AmountA)
            pool.TokenBReserve = add(pool.TokenBReserve, pendingTx.AmountB)

        case "stake":
            pool.TokenAReserve = add(pool.TokenAReserve, pendingTx.AmountA)
            pool.TokenBReserve = add(pool.TokenBReserve, pendingTx.AmountB)
            pool.LpTotal = add(pool.LpTotal, pendingTx.AmountLP)

            // update the liquidity provider record
            if _, exists := pool.LiquidityProvider[pendingTx.User]; exists {
                pool.LiquidityProvider[pendingTx.User] = add(pool.LiquidityProvider[pendingTx.User], pendingTx.AmountLP)
            } else {
                pool.LiquidityProvider[pendingTx.User] = pendingTx.AmountLP
            }

        case "unstake":
            pool.TokenAReserve = dec(pool.TokenAReserve, pendingTx.AmountA)
            pool.TokenBReserve = dec(pool.TokenBReserve, pendingTx.AmountB)
            pool.LpTotal = dec(pool.LpTotal, pendingTx.AmountLP)

            // update the liquidity provider record
            if userLPInPool, exists := pool.LiquidityProvider[pendingTx.User]; exists {
                pool.LiquidityProvider[pendingTx.User] = dec(userLPInPool, pendingTx.AmountLP)
                if CompareNum(pool.LiquidityProvider[pendingTx.User], "0") == "Equal" {
                    delete(pool.LiquidityProvider, pendingTx.User)
                }
            }
        }

        pendingTx.Processed = true
        pendingTxBytes, _ := json.Marshal(pendingTx)
        stub.PutState("pending_tx_"+pendingTx.TxID, pendingTxBytes)

        processedTxIDs = append(processedTxIDs, pendingTx.TxID)
        processedCount++
    }

    // update the pool state
    txTimestamp, _ := stub.GetTxTimestamp()
    timestamp := txTimestamp.GetSeconds()
    pool.LastUpdateTime = timestamp
    pool.NewPrice = div(pool.TokenBReserve, pool.TokenAReserve, "10")

    newPool, err := json.Marshal(pool)
    if err != nil {
        return shim.Error("序列化池子失败")
    }

    err = stub.PutState(poolAddress, newPool)
    if err != nil {
        return shim.Error("保存池子状态失败")
    }

    result := fmt.Sprintf("批量处理完成: 处理了 %d 个待处理交易", processedCount)
    return shim.Success([]byte(result))
}

// GetPendingStatus: state of the queued transactions
func (d *DEXManageChainCode) GetPendingStatus(stub shim.ChaincodeStubInterface, args []string) pb.Response {
    // read all queued transactions
    iterator, err := stub.GetStateByRange("pending_tx_", "pending_tx_~")
    if err != nil {
        return shim.Error("获取待处理交易失败: " + err.Error())
    }
    defer iterator.Close()

    pendingCount := 0
    processedCount := 0

    for iterator.HasNext() {
        queryResponse, err := iterator.Next()
        if err != nil {
            continue
        }

        var pendingTx PendingTransaction
        err = json.Unmarshal(queryResponse.Value, &pendingTx)
        if err != nil {
            continue
        }

        if pendingTx.Processed {
            processedCount++
        } else {
            pendingCount++
        }
    }

    result := fmt.Sprintf("待处理交易: %d, 已处理交易: %d", pendingCount, processedCount)
    return shim.Success([]byte(result))
}

func main(){
     err := shim.Start(new(DEXManageChainCode))
     if err != nil {
         fmt.Printf("Error starting Token Manage chaincode: %s ",err)
     }
}
