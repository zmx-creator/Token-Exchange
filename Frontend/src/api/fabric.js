import axios from 'axios'

const instance = axios.create({
  baseURL: 'http://localhost:8080/api/defi',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

instance.interceptors.request.use(
  config => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  error => {
    return Promise.reject(error)
  }
)

instance.interceptors.response.use(
  response => {
    return response.data
  },
  error => {
    console.error('API Error:', error.response || error)
    return Promise.reject(error)
  }
)

const fabricAPI = {
  testConnection() {
    return instance.get('/test/connection')
  },

  getBlockchainInfo() {
    return instance.get('/info')
  },

  getNodesInfo() {
    return instance.get('/nodes/info')
  },

  getPeers() {
    return instance.get('/peers')
  },

  getOrderers() {
    return instance.get('/orderers')
  },

  getNodeLogs(nodeName) {
    return instance.get(`/nodes/${nodeName}/logs`)
  },

  getChaincodeStatus() {
    return instance.get('/chaincode/status')
  },

  createUserAccount(userData) {
    return instance.post('/user/create', userData)
  },

  getUserAccount(userId) {
    return instance.get(`/user/${userId}`)
  },

  getUserBalance(userId, token) {
    return instance.get(`/user/${userId}/balance/${token}`)
  },

  getAllUserBalances(userId) {
    return instance.get(`/user/${userId}/balances`)
  },

  updateUserAccount(data) {
    return instance.post('/user/update', data)
  },

  deleteUserAccount(userId) {
    return instance.delete(`/user/${userId}`)
  },

  getAllUsers() {
    return instance.get('/users/all')
  },

  initTokens() {
    return instance.post('/token/init')
  },

  getToken(tokenType) {
    return instance.get(`/token/${tokenType}`)
  },

  getTotalSupply(tokenType) {
    return instance.get(`/token/${tokenType}/total-supply`)
  },

  initLiquidityPool() {
    return instance.post('/liquidity-pool/init')
  },

  getLiquidityPool(address) {
    return instance.get(`/liquidity-pool/${address}`)
  },

  updateLiquidityPool(data) {
    return instance.post('/liquidity-pool/update', data)
  },

  buyTokenA(data) {
    return instance.post('/trade/buyA', data)
  },

  buyTokenB(data) {
    return instance.post('/trade/buyB', data)
  },

  stake(data) {
    return instance.post('/liquidity/stake', data)
  },

  unstake(data) {
    return instance.post('/liquidity/unstake', data)
  },

  transfer(data) {
    return instance.post('/transfer', data)
  },

  transferFrom(data) {
    return instance.post('/transfer/from', data)
  },

  giveAllowance(data) {
    return instance.post('/allowance', data)
  },

  searchTransactions(user, type) {
    return instance.get(`/transactions/${user}/${type}`)
  }
}

export default fabricAPI
